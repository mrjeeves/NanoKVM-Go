# Changelog

Notable changes to CEC KVM Go and its upstream NanoKVM-Go base.

## CEC KVM Go 0.1.17 - 2026-12-31

- Bundle MyOwnMesh 0.4.14 for signed fleet approvals and membership updates. The bridge is checked against AllMyStuff 0.6.29.

## CEC KVM Go 0.1.16 - 2026-12-25

- Bundle MyOwnMesh 0.4.12 for more reliable connections to AllMyStuff 0.6.11. The daemon can use relay hints to select routes and retry lost replies.

## CEC KVM Go 0.1.15 - 2026-12-20

- MyOwnMesh 0.4.10 and AllMyStuff 0.5.17 compatibility. A claimed Go now follows fleet venue changes, loads the venue's STUN and TURN servers for the web viewer and keeps power updates working on standby links.

## CEC KVM Go 0.1.14 - 2026-12-19

- MyOwnMesh 0.4.8 answers new and returning viewers while avoiding repeated replies to routine presence updates.

## CEC KVM Go 0.1.13 - 2026-12-18

- MyOwnMesh 0.4.7 uses fewer sockets when finding a route to a viewer. It also releases relay sockets when their connections close.

## CEC KVM Go 0.1.12 - 2026-12-18

- MyOwnMesh 0.4.6 lets several meshes use one connection to an upgraded venue. Older venues keep a separate connection per mesh.
- When a device stops answering, the Go limits retries and can reconnect as soon as the device announces itself again.

## CEC KVM Go 0.1.11 - 2026-12-18

- MyOwnMesh 0.4.5 closes TCP and TLS relay connections when a session ends and fixes interrupted reads during two-way traffic. This helps the Go reconnect after a network change.
- AllMyStuff now identifies the board as NanoKVM-Go and keeps appliance storage out of Fleetfiles.

## CEC KVM Go 0.1.10 - 2026-12-17

- Approved AllMyStuff managers can now reach the Go while its attached computer is powered off. With a compatible AllMyStuff build, open the KVM from the managed fleet to use power controls, watch startup, send keyboard and mouse input, or insert remote media.
- Keep the Go and the fleet bridge hosts online. If the attached computer hosts a bridge, move that bridge to another eligible computer before shutting it down.
- Temporary manager and support sessions are limited to console operations. Appliance settings and support approvals require separate authority. The Go rechecks fleet roles on renewal and expires manager access after 55 seconds without a renewal.

## CEC KVM Go 0.1.9 - 2026-12-15

- Bundle MyOwnMesh 0.4.2 to help peers recover missing signed fleet membership changes when duplicate entries obscure the differences.

## CEC KVM Go 0.1.8 - 2026-12-13

- Bundle MyOwnMesh 0.4.1 to slow retries and suppress repeated error logs when an mDNS socket fails. Pending discovery queries now stop when the server closes.

## CEC KVM Go 0.1.7 - 2026-12-13

- Bundle MyOwnMesh 0.4.0. Mesh data channels negotiate hybrid post-quantum TLS with upgraded AllMyStuff peers and use classical DTLS with older peers by default.
- Include MyOwnMesh fixes for reconnecting peers and handling congestion on reliable queues. KVM video continues to use its separate encrypted media track.

## CEC KVM Go 0.1.6 - 2026-12-13

- Keep claimed Go devices grouped with the same fleet in compatible AllMyStuff builds after a fleet rename or a change of claiming device. AllMyStuff can distinguish fleets that share a name. [AllMyStuff #365](https://github.com/mrjeeves/AllMyStuff/pull/365)

## CEC KVM Go 0.1.5 - 2026-12-09

- Present an ISO, disk image, or physical USB drive from AllMyStuff to the attached computer as read-only USB media. The Go fetches the parts the computer reads, so it can mount an image before the full file transfers.
- Use an authenticated direct connection when the AllMyStuff source can reach the Go on the local network. Transfers can fall back to AllMyStuff Sites. USB networking (NCM) is optional.
- Remote media on the Go requires an AllMyStuff build with the advertised Site port fix ([AllMyStuff #359](https://github.com/mrjeeves/AllMyStuff/pull/359)).

## CEC KVM Go 0.1.4 - 2026-12-07

- Give each Go a persistent USB serial in normal and HID-only mode. Keep any custom USB serial configured on the appliance.
- Let compatible CECSupport and AllMyStuff builds offer to move an assigned Go when another computer in the same fleet detects it over USB. Confirming a move checks that the previous assignment still matches.

## CEC KVM Go 0.1.3 - 2026-12-07

- Open the Go web console through an authorized AllMyStuff Site using the mesh identity. Direct browser visits continue to use the regular KVM login.
- Let CECSupport show an owned Go's support number and approve requests. Temporary technicians cannot grant additional access.

## CEC KVM Go 0.1.2 - 2026-12-06

- Detect host power using HDMI, USB, and the optional physical sensor. Any active input can report the host as powered.
- Send the current power state and subsequent changes to authorized AllMyStuff peers.
- Show the state of each input in the web console’s Power menu on hover or keyboard focus.

## CEC KVM Go 0.1.1 - 2026-12-03

- Bundle MyOwnMesh 0.3.22 with WebRTC receiver queue, connection recovery, and heartbeat fixes.
- Complete in-place conversion of factory NanoKVM Go devices, including service startup, update keyring verification, and default USB disk setup. An interrupted disk setup can resume on the next install.
- Reuse OpenCV from the ARMv7 build image to shorten firmware packaging.

## CEC KVM Go 0.1.0 - 2026-12-01

- First CEC KVM Go release, based on Sipeed NanoKVM-Go 0.2.7.
- Use AllMyStuff to claim the Go and control the HDMI and USB target. Includes MyOwnMesh 0.3.21.
- Open AllMyStuff settings from the CEC-branded console to manage claiming and support access.
- Connect a new 5 GiB virtual disk by default when space allows. It includes the CEC drive icon and CEC Support launcher.
- Use the CEC GitHub release channel for signed application updates.

## 0.2.7 - 2026-11-05

- Support custom HTTP/HTTPS update servers with persistent settings and stable and preview channels.
- Add a localized update-server switch and editor, and prevent online installation while server settings have unsaved changes.
- Report update check failures separately from installation failures.
- Preserve spaces in OCR recognition results.

## 0.2.6 - 2026-11-04

- Remove the speaker_read MCP tool; agents transcribe audio from their WebRTC media session.
- Update frontend dependencies.

## 0.2.5 - 2026-10-30

- Add virtual media management and file sharing with file browsing and transfers, and restore local write access after USB host ejection.
- Add FRP, Cloudflare Tunnel, ZeroTier, and NetBird remote-access extensions with shared controls and two-factor protection, and fix NetBird restart crashes.
- Add on-device network setup with privacy consent, verification codes, and pairing status, and streamline Tailscale provider switching.
- Support WPA3/SAE Wi-Fi, including short and UTF-8 passwords, while preserving WPA2 compatibility.
- Add one-scan Wi-Fi setup from camera and screenshot QR codes.
- Add replayable onboarding tours for desktop and mobile users.
- Add picture-in-picture and preserve video sessions across layout changes, with clearer WebRTC fallback guidance.
- Extend two-factor protection to Web Terminal and Finger Robot press and arm-replacement actions.
- Coordinate local and USB storage ownership and keep keyboard and mouse HID working across storage conflicts.
- Enforce image upload size and free-space limits, and improve failure feedback for uploads, scripts, WoL history, and timelapse deletion.
- Reduce memory and CPU use, and refresh the device clock after timezone changes without restarting.
- Require firmware v1.0.10.

## 0.2.4 - 2026-09-24

- Persist Sipeed network consent and remove region restrictions for Sipeed Tailscale mode.
- Refresh remote-network feature settings and stabilize device pairing.
- Load Screen Timelapse playback on demand.
- Stop polling disconnected Finger Robot hardware while idle.
- Automatically dismiss the bandwidth warning after two seconds.

## 0.2.3 - 2026-09-23

- Add Sipeed-managed remote networking with pairing and device management.
- Improve Tailscale login, network cleanup, and mode switching.
- Add confirmed Finger Robot arm replacement and improve servo feedback.
- Improve AP Wi-Fi provisioning with scan-first setup and mobile-friendly network lists.
- Align MCP screenshots and pointer coordinates, and stabilize pointer capture and release.
- Improve Wi-Fi scanning, SSID scrolling, and screenshots on the device screen.

## 0.2.2 - 2026-09-04

- Keep pointer input aligned with video under Safari page zoom and scaled layouts.
- Restore the floating toolbar after orientation changes and align input calibration controls.
- Allow deleting the current Screen Timelapse day while protecting active recordings from automatic cleanup.
- Fix Screen Timelapse playback and search-result layouts on mobile screens.

## 0.2.1 - 2026-09-04

- Keep the pointer mode in sync between the browser and the device screen.
- Improve desktop and Portal viewport behavior, mobile safe areas, and interaction without a video signal.
- Improve Screen Timelapse recording controls, retention handling, and recording quality.
- Add Wi-Fi preset management with persistent boot fallback and improve touch responsiveness.

## 0.2.0 - 2026-09-01

- Add per-session input with multitouch and WebHID support, and recover from input lag.
- Add automatic and four-point input calibration with shared profiles and Portal crop controls.
- Integrate USB network controls into Virtual Devices and improve iPhone home-screen guidance.
- Validate EDID uploads, add the 4K50 preset, and stabilize virtual audio and EDID switching.
- Improve Finger Robot reliability.
- Improve video-mode transitions, Direct-mode audio, terminal, and fullscreen behavior.

## Earlier releases

See the Debian changelogs for the [application](debhelper/packages/nanokvm-go/debian/changelog)
and [device services](debhelper/packages/kvmcomm/debian/changelog).
