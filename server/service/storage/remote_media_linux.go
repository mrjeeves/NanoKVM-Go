//go:build linux

package storage

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"NanoKVM-Server/middleware"
	"NanoKVM-Server/proto"
	"NanoKVM-Server/utils"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	log "github.com/sirupsen/logrus"
)

const (
	remoteMediaMount = "/run/allmystuff-remote-media"
	remoteMediaCache = "/var/cache/nanokvm/remote-media"
	remoteChunkSize  = 1024 * 1024
	remoteReadWait   = 30 * time.Second
	remoteReconnect  = 2 * time.Minute
	remoteCacheMax   = 256 * 1024 * 1024
	remoteCacheFloor = 8 * 1024 * 1024
	remoteCacheSpare = 128 * 1024 * 1024
	remotePrefetch   = 32 * 1024 * 1024
)

type remoteMediaManager struct {
	// Serialize mount changes without blocking the polling client's range reads.
	transition sync.Mutex
	mu         sync.Mutex
	active     *remoteSession
}

func recoverUSBAtStartup(s *Service) {
	status, err := readDiskStatus()
	if err != nil || !isRemoteBacking(status.Backing) {
		return
	}
	if err := s.detachRemoteBacking(status.Backing, true); err != nil {
		log.Warnf("remove interrupted remote media: %s", err)
		return
	}
	_ = syscall.Unmount(remoteMediaMount, syscall.MNT_DETACH)
	_ = os.Remove(utils.VirtualMediaMetadata)
}

func isRemoteBacking(file string) bool {
	return filepath.Dir(file) == remoteMediaMount && utils.IsMediaFile(file)
}

func remoteOwner(c *gin.Context) string {
	if peer := middleware.MeshPeer(c.Request); peer != "" {
		return "mesh:" + peer
	}
	return "local:" + c.GetString("username")
}

type remoteManifest struct {
	Session string `json:"session"`
	Name    string `json:"name"`
	Size    int64  `json:"size"`
	Cdrom   bool   `json:"cdrom"`
	Source  string `json:"source"`
	Label   string `json:"label"`
}

type remoteReadRequest struct {
	Kind   string `json:"kind"`
	ID     uint64 `json:"id"`
	Offset int64  `json:"offset"`
	Length int    `json:"length"`
}

type remoteStatus struct {
	Kind    string `json:"kind"`
	Message string `json:"message,omitempty"`
}

type remoteReply struct {
	data []byte
	err  error
}

type wsRangeProvider struct {
	conn    *websocket.Conn
	writeMu sync.Mutex
	mu      sync.Mutex
	nextID  atomic.Uint64
	pending map[uint64]chan remoteReply
	done    chan struct{}
	err     error
}

type reconnectingRangeProvider struct {
	mu         sync.Mutex
	current    remoteRangeConnection
	changed    chan struct{}
	done       chan struct{}
	closed     bool
	generation uint64
	once       sync.Once
}

type chunkFlight struct {
	done chan struct{}
	data []byte
	err  error
}

type remoteRangeProvider interface {
	readAt(context.Context, int64, int) ([]byte, error)
	doneSignal() <-chan struct{}
}

// remoteRangeConnection is one live path back to the machine holding the
// media. WebSocket is the fast path; the HTTP long-poll implementation is a
// compatibility path for site relays that cannot preserve an Upgrade.
type remoteRangeConnection interface {
	readAt(context.Context, int64, int) ([]byte, error)
	closePermanently()
}

type pagedImage struct {
	size      int64
	chunkSize int64
	cacheDir  string
	provider  remoteRangeProvider
	mu        sync.Mutex
	flights   map[int64]*chunkFlight
	cacheMu   sync.Mutex
	maxChunks int
	cacheTick uint64
	cached    map[int64]uint64
}

type remoteRoot struct {
	fs.Inode
	image *pagedImage
	name  string
}

type remoteFile struct {
	fs.Inode
	image *pagedImage
}

type remoteSession struct {
	manifest remoteManifest
	owner    string
	provider *reconnectingRangeProvider
	image    *pagedImage
	server   *fuse.Server
	file     string
	poll     *pollRangeProvider
	ready    atomic.Bool
}

var remoteUpgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 1024,
	CheckOrigin:     utils.CheckWebSocketOrigin,
}

func newRemoteMediaManager() *remoteMediaManager { return &remoteMediaManager{} }

func remoteMediaAvailable() (bool, string) {
	if info, err := os.Stat("/dev/fuse"); err != nil {
		return false, "/dev/fuse is unavailable; install the matching KVM FUSE module"
	} else if info.Mode()&os.ModeDevice == 0 {
		return false, "/dev/fuse is not a device"
	}
	return true, ""
}

func (s *Service) RemoteMediaEnabled(c *gin.Context) {
	var rsp proto.Response
	enabled, reason := remoteMediaAvailable()
	rsp.OkRspWithData(c, gin.H{
		"enabled":   enabled,
		"reason":    reason,
		"chunkSize": remoteChunkSize,
	})
}

func sanitizeRemoteName(name string, cdrom bool) string {
	name = filepath.Base(name)
	name = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r) {
			return r
		}
		return '_'
	}, name)
	if len(name) > 200 || !utils.IsMediaFile(name) {
		if cdrom {
			return "remote.iso"
		}
		return "remote.img"
	}
	return name
}

func sanitizeSession(session string) string {
	session = strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			return r
		}
		return -1
	}, session)
	if session == "" {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return session
}

func (s *Service) RemoteMedia(c *gin.Context) {
	var rsp proto.Response
	if ok, reason := remoteMediaAvailable(); !ok {
		rsp.ErrRsp(c, -1, reason)
		return
	}
	conn, err := remoteUpgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}

	conn.SetReadLimit(4096)
	_ = conn.SetReadDeadline(time.Now().Add(10 * time.Second))
	_, raw, err := conn.ReadMessage()
	_ = conn.SetReadDeadline(time.Time{})
	conn.SetReadLimit(remoteChunkSize + 8)
	if err != nil {
		_ = conn.Close()
		return
	}
	var manifest remoteManifest
	if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Size <= 0 {
		_ = conn.WriteJSON(remoteStatus{Kind: "error", Message: "invalid remote-media manifest"})
		_ = conn.Close()
		return
	}
	manifest.Session = sanitizeSession(manifest.Session)
	manifest.Name = sanitizeRemoteName(manifest.Name, manifest.Cdrom)

	connection := newWSRangeProvider(conn)
	owner := remoteOwner(c)

	s.remote.mu.Lock()
	active := s.remote.active
	if active != nil && active.owner == owner && active.ready.Load() && active.matches(manifest) && active.provider.attach(connection) {
		s.remote.mu.Unlock()
		go connection.run()
		_ = connection.writeJSON(remoteStatus{Kind: "mounted"})
		<-connection.done
		s.remote.connectionLost(s, active, connection)
		return
	}
	s.remote.mu.Unlock()

	session := newRemoteSession(manifest, owner, connection)
	go connection.run()
	s.remote.transition.Lock()
	err = s.remote.activate(s, session)
	if err == nil {
		err = session.start(s)
		if err != nil {
			_ = connection.writeJSON(remoteStatus{Kind: "error", Message: err.Error()})
			s.remote.clear(session)
			s.remote.transition.Unlock()
			return
		}
	}
	s.remote.transition.Unlock()
	if err != nil {
		_ = connection.writeJSON(remoteStatus{Kind: "error", Message: err.Error()})
		session.provider.close()
		return
	}
	_ = connection.writeJSON(remoteStatus{Kind: "mounted"})
	go session.image.backgroundFill()
	<-connection.done
	s.remote.connectionLost(s, session, connection)
}

func newRemoteSession(manifest remoteManifest, owner string, connection remoteRangeConnection) *remoteSession {
	provider := newReconnectingRangeProvider(connection)
	image := &pagedImage{
		size: manifest.Size, chunkSize: remoteChunkSize,
		cacheDir: filepath.Join(remoteMediaCache, manifest.Session),
		provider: provider, flights: make(map[int64]*chunkFlight), cached: make(map[int64]uint64),
	}
	return &remoteSession{manifest: manifest, owner: owner, provider: provider, image: image}
}

// activate and closeActive require transition to be held.
func (m *remoteMediaManager) activate(s *Service, session *remoteSession) error {
	if err := m.closeActive(s, nil, false); err != nil {
		return err
	}
	m.mu.Lock()
	m.active = session
	m.mu.Unlock()
	return nil
}

func (m *remoteMediaManager) closeActive(s *Service, expected *remoteSession, force bool) error {
	m.mu.Lock()
	active := m.active
	m.mu.Unlock()
	if active == nil || (expected != nil && active != expected) {
		return nil
	}
	if err := s.detachRemoteBacking(active.file, force); err != nil {
		return err
	}
	m.clear(active)
	return nil
}

func (m *remoteMediaManager) clear(active *remoteSession) {
	m.mu.Lock()
	m.active = nil
	m.mu.Unlock()
	active.provider.close()
	active.release()
	_ = os.Remove(utils.VirtualMediaMetadata)
}

func (m *remoteMediaManager) localOperation() func() {
	m.transition.Lock()
	return func() {
		defer m.transition.Unlock()
		m.mu.Lock()
		active := m.active
		m.mu.Unlock()
		if active != nil {
			status, err := readDiskStatus()
			if err == nil && status.Backing != active.file {
				m.clear(active)
			}
		}
	}
}

func (m *remoteMediaManager) connectionLost(s *Service, session *remoteSession, connection remoteRangeConnection) {
	generation, detached := session.provider.detach(connection)
	if !detached {
		return
	}
	go func() {
		timer := time.NewTimer(remoteReconnect)
		defer timer.Stop()
		select {
		case <-timer.C:
		case <-session.provider.done:
			return
		}
		m.transition.Lock()
		defer m.transition.Unlock()
		if session.provider.stillDetached(generation) {
			if err := m.closeActive(s, session, true); err != nil {
				log.Warnf("eject disconnected remote media: %s", err)
			}
		}
	}()
}

func (s *remoteSession) matches(manifest remoteManifest) bool {
	return s.manifest.Session == manifest.Session && s.manifest.Name == manifest.Name &&
		s.manifest.Size == manifest.Size && s.manifest.Cdrom == manifest.Cdrom
}

func newWSRangeProvider(conn *websocket.Conn) *wsRangeProvider {
	return &wsRangeProvider{conn: conn, pending: make(map[uint64]chan remoteReply), done: make(chan struct{})}
}

func newReconnectingRangeProvider(connection remoteRangeConnection) *reconnectingRangeProvider {
	return &reconnectingRangeProvider{
		current: connection,
		changed: make(chan struct{}),
		done:    make(chan struct{}),
	}
}

func (p *reconnectingRangeProvider) notifyLocked() {
	close(p.changed)
	p.changed = make(chan struct{})
}

func (p *reconnectingRangeProvider) attach(connection remoteRangeConnection) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed || p.current != nil {
		return false
	}
	p.current = connection
	p.generation++
	p.notifyLocked()
	return true
}

func (p *reconnectingRangeProvider) detach(connection remoteRangeConnection) (uint64, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current != connection {
		return p.generation, false
	}
	p.current = nil
	p.generation++
	p.notifyLocked()
	return p.generation, true
}

func (p *reconnectingRangeProvider) stillDetached(generation uint64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return !p.closed && p.current == nil && p.generation == generation
}

func (p *reconnectingRangeProvider) readAt(ctx context.Context, offset int64, length int) ([]byte, error) {
	for {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return nil, errors.New("remote-media session closed")
		}
		connection := p.current
		changed := p.changed
		p.mu.Unlock()

		if connection == nil {
			select {
			case <-changed:
				continue
			case <-p.done:
				return nil, errors.New("remote-media session closed")
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		data, err := connection.readAt(ctx, offset, length)
		if err == nil {
			return data, nil
		}
		p.detach(connection)
	}
}

func (p *reconnectingRangeProvider) doneSignal() <-chan struct{} { return p.done }

func (p *reconnectingRangeProvider) close() {
	p.once.Do(func() {
		p.mu.Lock()
		p.closed = true
		connection := p.current
		p.current = nil
		p.notifyLocked()
		p.mu.Unlock()
		if connection != nil {
			connection.closePermanently()
		}
		close(p.done)
	})
}

func (p *wsRangeProvider) writeJSON(value any) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	return p.conn.WriteJSON(value)
}

func (p *wsRangeProvider) closePermanently() {
	p.writeMu.Lock()
	_ = p.conn.WriteControl(
		websocket.CloseMessage,
		websocket.FormatCloseMessage(websocket.CloseNormalClosure, "unmounted"),
		time.Now().Add(time.Second),
	)
	p.writeMu.Unlock()
	_ = p.conn.Close()
}

func (p *wsRangeProvider) doneSignal() <-chan struct{} { return p.done }

func (p *wsRangeProvider) run() {
	defer close(p.done)
	for {
		kind, data, err := p.conn.ReadMessage()
		if err != nil {
			p.fail(err)
			return
		}
		if kind != websocket.BinaryMessage || len(data) < 8 {
			continue
		}
		id := binary.BigEndian.Uint64(data[:8])
		p.mu.Lock()
		ch := p.pending[id]
		delete(p.pending, id)
		p.mu.Unlock()
		if ch != nil {
			ch <- remoteReply{data: append([]byte(nil), data[8:]...)}
		}
	}
}

func (p *wsRangeProvider) fail(err error) {
	p.mu.Lock()
	p.err = err
	pending := p.pending
	p.pending = make(map[uint64]chan remoteReply)
	p.mu.Unlock()
	for _, ch := range pending {
		ch <- remoteReply{err: err}
	}
}

func (p *wsRangeProvider) readAt(ctx context.Context, offset int64, length int) ([]byte, error) {
	id := p.nextID.Add(1)
	ch := make(chan remoteReply, 1)
	p.mu.Lock()
	if p.err != nil {
		err := p.err
		p.mu.Unlock()
		return nil, err
	}
	p.pending[id] = ch
	p.mu.Unlock()
	if err := p.writeJSON(remoteReadRequest{Kind: "read", ID: id, Offset: offset, Length: length}); err != nil {
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return nil, err
	}
	timer := time.NewTimer(remoteReadWait)
	defer timer.Stop()
	select {
	case reply := <-ch:
		if reply.err != nil {
			return nil, reply.err
		}
		if len(reply.data) != length {
			return nil, fmt.Errorf("short remote read: got %d, want %d", len(reply.data), length)
		}
		return reply.data, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-timer.C:
		p.mu.Lock()
		delete(p.pending, id)
		p.mu.Unlock()
		return nil, errors.New("remote-media read timed out")
	}
}

func (p *pagedImage) chunkLength(index int64) int {
	offset := index * p.chunkSize
	remain := p.size - offset
	if remain <= 0 {
		return 0
	}
	if remain < p.chunkSize {
		return int(remain)
	}
	return int(p.chunkSize)
}

func (p *pagedImage) cachedChunk(index int64) ([]byte, error) {
	file, err := p.openCachedChunk(index)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data := make([]byte, p.chunkLength(index))
	_, err = io.ReadFull(file, data)
	return data, err
}

func (p *pagedImage) openCachedChunk(index int64) (*os.File, error) {
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	p.ensureCacheStateLocked()
	file, err := os.Open(filepath.Join(p.cacheDir, fmt.Sprintf("%016x.chunk", index)))
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil || info.Size() != int64(p.chunkLength(index)) {
		_ = file.Close()
		if err == nil {
			err = io.ErrUnexpectedEOF
		}
		return nil, err
	}
	p.cacheTick++
	p.cached[index] = p.cacheTick
	return file, nil
}

func (p *pagedImage) readCached(index int64, within int, dest []byte) bool {
	file, err := p.openCachedChunk(index)
	if err != nil {
		return false
	}
	defer file.Close()
	_, err = file.ReadAt(dest, int64(within))
	return err == nil
}

func (p *pagedImage) writeChunk(index int64, data []byte) error {
	if err := os.MkdirAll(p.cacheDir, 0o700); err != nil {
		return err
	}
	p.cacheMu.Lock()
	defer p.cacheMu.Unlock()
	p.ensureCacheStateLocked()
	if _, exists := p.cached[index]; !exists && len(p.cached) >= p.maxChunks {
		var oldestIndex int64
		var oldestTick uint64
		found := false
		for cachedIndex, tick := range p.cached {
			if !found || tick < oldestTick {
				oldestIndex, oldestTick, found = cachedIndex, tick, true
			}
		}
		if found {
			oldestPath := filepath.Join(p.cacheDir, fmt.Sprintf("%016x.chunk", oldestIndex))
			if err := os.Remove(oldestPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
			delete(p.cached, oldestIndex)
		}
	}
	path := filepath.Join(p.cacheDir, fmt.Sprintf("%016x.chunk", index))
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		return err
	}
	p.cacheTick++
	p.cached[index] = p.cacheTick
	return nil
}

func (p *pagedImage) ensureCacheStateLocked() {
	if p.cached == nil {
		p.cached = make(map[int64]uint64)
	}
	if p.maxChunks < 1 {
		p.maxChunks = int((p.size + p.chunkSize - 1) / p.chunkSize)
		if p.maxChunks < 1 {
			p.maxChunks = 1
		}
	}
}

func (p *pagedImage) getChunk(ctx context.Context, index int64) ([]byte, error) {
	if data, err := p.cachedChunk(index); err == nil {
		return data, nil
	}
	p.mu.Lock()
	if flight := p.flights[index]; flight != nil {
		p.mu.Unlock()
		select {
		case <-flight.done:
			return flight.data, flight.err
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	flight := &chunkFlight{done: make(chan struct{})}
	p.flights[index] = flight
	p.mu.Unlock()
	length := p.chunkLength(index)
	data, err := p.provider.readAt(ctx, index*p.chunkSize, length)
	if err == nil && len(data) != length {
		err = io.ErrUnexpectedEOF
	}
	if err == nil {
		err = p.writeChunk(index, data)
	}
	flight.data, flight.err = data, err
	close(flight.done)
	p.mu.Lock()
	delete(p.flights, index)
	p.mu.Unlock()
	return data, err
}

func (p *pagedImage) readAt(ctx context.Context, dest []byte, offset int64) (int, error) {
	if offset < 0 || offset >= p.size {
		return 0, io.EOF
	}
	if int64(len(dest)) > p.size-offset {
		dest = dest[:p.size-offset]
	}
	written := 0
	for written < len(dest) {
		position := offset + int64(written)
		index := position / p.chunkSize
		within := int(position % p.chunkSize)
		next := min(len(dest)-written, p.chunkLength(index)-within)
		target := dest[written : written+next]
		if !p.readCached(index, within, target) {
			chunk, err := p.getChunk(ctx, index)
			if err != nil {
				return written, err
			}
			copy(target, chunk[within:])
		}
		written += next
	}
	return written, nil
}

func (p *pagedImage) backgroundFill() {
	ctx := context.Background()
	chunks := (p.size + p.chunkSize - 1) / p.chunkSize
	prefetchChunks := int64(remotePrefetch / remoteChunkSize)
	if chunks > prefetchChunks {
		chunks = prefetchChunks
	}
	for index := int64(0); index < chunks; index++ {
		select {
		case <-p.provider.doneSignal():
			return
		default:
		}
		if _, err := p.getChunk(ctx, index); err != nil {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (r *remoteRoot) OnAdd(ctx context.Context) {
	child := r.NewPersistentInode(ctx, &remoteFile{image: r.image}, fs.StableAttr{Mode: syscall.S_IFREG, Ino: 2})
	r.AddChild(r.name, child, false)
}

func (r *remoteRoot) Getattr(_ context.Context, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0o555
	return 0
}

func (f *remoteFile) Getattr(_ context.Context, _ fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0o444
	out.Size = uint64(f.image.size)
	return 0
}

func (f *remoteFile) Open(_ context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	if flags&(syscall.O_WRONLY|syscall.O_RDWR) != 0 {
		return nil, 0, syscall.EROFS
	}
	// This inode belongs to one read-only media session. Let the kernel
	// reuse its pages and issue read-ahead for sequential USB reads.
	return nil, fuse.FOPEN_KEEP_CACHE, 0
}

func (f *remoteFile) Read(ctx context.Context, _ fs.FileHandle, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	n, err := f.image.readAt(ctx, dest, off)
	if err != nil && !errors.Is(err, io.EOF) {
		log.Warnf("remote media read at %d failed: %s", off, err)
		return nil, syscall.EIO
	}
	return fuse.ReadResultData(dest[:n]), 0
}

func (s *remoteSession) start(service *Service) error {
	// A server update/restart kills the userspace FUSE process without giving it
	// a chance to unmount. The kernel then retains a dead mount that returns
	// ENOTCONN, and RemoveAll cannot repair it. Detach that stale mount before
	// constructing the next session; EINVAL/ENOENT simply mean there was none.
	if err := syscall.Unmount(remoteMediaMount, syscall.MNT_DETACH); err != nil &&
		!errors.Is(err, syscall.EINVAL) && !errors.Is(err, syscall.ENOENT) {
		return fmt.Errorf("detach stale remote-media mount: %w", err)
	}
	if err := os.MkdirAll(remoteMediaMount, 0o700); err != nil {
		return err
	}
	// A single KVM can expose only one mass-storage image at a time. Clear stale
	// session chunks before sizing the new bounded cache so interrupted sessions
	// cannot slowly fill the appliance filesystem.
	if err := os.RemoveAll(remoteMediaCache); err != nil {
		return err
	}
	if err := os.MkdirAll(s.image.cacheDir, 0o700); err != nil {
		return err
	}
	maxChunks, err := remoteCacheChunks(s.image.cacheDir, s.image.size)
	if err != nil {
		return err
	}
	s.image.maxChunks = maxChunks
	root := &remoteRoot{image: s.image, name: s.manifest.Name}
	server, err := fs.Mount(remoteMediaMount, root, &fs.Options{MountOptions: fuse.MountOptions{
		FsName: "allmystuff-remote-media", Name: "allmystuff", DirectMount: true,
		MaxReadAhead: remoteChunkSize,
	}})
	if err != nil {
		return fmt.Errorf("mount remote-media FUSE file: %w", err)
	}
	s.server = server
	s.file = filepath.Join(remoteMediaMount, s.manifest.Name)

	// Prime the firmware-visible boot layout before USB enumeration. Reporting a
	// mounted LUN while El Torito/GPT reads still depend on a live mesh round trip
	// makes valid media disappear from firmware boot menus.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := s.image.primeBootMedia(ctx, s.manifest.Cdrom); err != nil {
		return fmt.Errorf("prime remote boot media: %w", err)
	}
	if err := service.attachMedia(s.file, s.manifest.Cdrom, true, false, true); err != nil {
		return err
	}
	payload, err := json.Marshal(map[string]string{
		"source": s.manifest.Source, "label": s.manifest.Label, "file": s.file,
	})
	if err == nil {
		temp := utils.VirtualMediaMetadata + ".tmp"
		err = os.WriteFile(temp, payload, 0o600)
		if err == nil {
			err = os.Rename(temp, utils.VirtualMediaMetadata)
		}
	}
	if err != nil {
		log.Warnf("record remote media: %s", err)
	}
	s.ready.Store(true)
	return nil
}

func (s *remoteSession) release() {
	if s.server != nil {
		if err := s.server.Unmount(); err != nil {
			log.Warnf("unmount remote media filesystem: %s", err)
		}
		s.server = nil
	}
	_ = os.Remove(remoteMediaMount)
	_ = os.RemoveAll(s.image.cacheDir)
}

func remoteCacheChunks(path string, imageSize int64) (int, error) {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return 0, fmt.Errorf("size remote-media cache: %w", err)
	}
	free := uint64(stat.Bavail) * uint64(stat.Bsize)
	usable := free / 4
	if free > remoteCacheSpare {
		usable = (free - remoteCacheSpare) / 4
	}
	if usable > remoteCacheMax {
		usable = remoteCacheMax
	}
	if usable < remoteCacheFloor {
		usable = free / 2
		if usable > remoteCacheFloor {
			usable = remoteCacheFloor
		}
	}
	chunks := int(usable / remoteChunkSize)
	if chunks < 3 {
		return 0, fmt.Errorf("remote-media cache needs at least %d bytes free", 6*remoteChunkSize)
	}
	imageChunks := (imageSize-1)/remoteChunkSize + 1
	if int64(chunks) > imageChunks {
		chunks = int(imageChunks)
	}
	return chunks, nil
}

var _ fs.NodeOnAdder = (*remoteRoot)(nil)
var _ fs.NodeGetattrer = (*remoteRoot)(nil)
var _ fs.NodeGetattrer = (*remoteFile)(nil)
var _ fs.NodeOpener = (*remoteFile)(nil)
var _ fs.NodeReader = (*remoteFile)(nil)
