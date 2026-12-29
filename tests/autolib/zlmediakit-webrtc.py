"""Exercise SDK media delivery using WHIP/WHEP on loopback."""
import asyncio
import ctypes as c
import http.server
from pathlib import Path
import sys
import threading
import time
import urllib.request
from urllib.parse import urlencode, urlsplit, parse_qs
from unittest.mock import patch

from aiortc import AudioStreamTrack, RTCCertificate, RTCConfiguration, RTCPeerConnection, RTCRtpSender, RTCSessionDescription, VideoStreamTrack
from aiortc.rtcdtlstransport import SRTP_AEAD_AES_128_GCM
from aiortc.rtp import RtcpSrPacket
from av import VideoFrame

ANSWER = c.CFUNCTYPE(None, c.c_void_p, *([c.c_char_p] * 4))
FRAME = c.CFUNCTYPE(c.c_int, c.c_void_p, c.c_void_p)
AUDIO = c.CFUNCTYPE(None, c.c_void_p, c.c_void_p, c.c_void_p)
DRAIN = c.CFUNCTYPE(None, c.c_void_p)
STREAM = b"rtc://__defaultVhost__/live/verify"
DTLS_1_2 = 0xFEFD
SENDER_CLOCK_OFFSET_SECONDS = 20
create_ssl_context = RTCCertificate._create_ssl_context
timed_out_callbacks = []


def dtls_1_2(certificate, srtp_profiles):
    context = create_ssl_context(certificate, srtp_profiles)
    context.set_min_proto_version(DTLS_1_2)
    context.set_max_proto_version(DTLS_1_2)
    return context


def bind(sdk, name, result, *arguments):
    function = getattr(sdk, name)
    function.restype = result
    function.argtypes = arguments
    return function


def gcm_profile(transport):
    return transport._ssl.get_selected_srtp_profile()


class IncreasingLuma(VideoStreamTrack):
    frames = 0

    async def recv(self):
        pts, time_base = await self.next_timestamp()
        image = VideoFrame(64, 48, "yuv420p")
        self.frames += 1
        for plane, sample in zip(image.planes, (16 + 3 * (self.frames % 72), 128, 128)):
            plane.update(bytes([sample]) * plane.buffer_size)
        image.pts, image.time_base = pts, time_base
        return image


def signal_server(sdk, first_media, adjusted_media, sender_reports):
    push = bind(sdk, "mk_webrtc_get_push_answer_sdp_with_session2", None,
                c.c_void_p, c.c_void_p, ANSWER, FRAME, AUDIO, c.c_char_p, c.c_char_p)
    play = bind(sdk, "mk_webrtc_get_answer_sdp_with_session", None,
                c.c_void_p, c.c_void_p, ANSWER, c.c_char_p, c.c_char_p, c.c_char_p)
    close = bind(sdk, "mk_webrtc_close_session", c.c_int, c.c_char_p, c.c_char_p)
    get_pts = bind(sdk, "mk_frame_get_pts", c.c_uint64, c.c_void_p)

    def observe(track, borrowed):
        if not borrowed:
            return
        first_media[track].set()
        if sender_reports.is_set():
            offset = get_pts(borrowed) - time.time_ns() // 1_000_000
            if abs(offset - SENDER_CLOCK_OFFSET_SECONDS * 1000) < 2000:
                adjusted_media[track].set()

    @FRAME
    def frame(_, borrowed):
        observe("video", borrowed)
        return 0

    @AUDIO
    def audio(_, track, borrowed):
        observe("audio", borrowed)

    class Handler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            if self.path not in ("/whip", "/whep") or self.headers.get_content_type() != "application/sdp":
                self.send_error(400)
                return
            offer = self.rfile.read(int(self.headers["Content-Length"]))
            complete = threading.Event()
            result = []

            @ANSWER
            def answer(_, sdp, session_id, token, error):
                result[:] = [sdp, session_id, token, error]
                complete.set()

            if self.path == "/whip":
                push(None, None, answer, frame, audio, offer, STREAM)
            else:
                play(None, None, answer, b"play", offer, STREAM)
            if not complete.wait(12):
                # The SDK may still invoke these callbacks after the HTTP request ends.
                timed_out_callbacks.append((answer, frame, audio))
                sys.stderr.write("SDK SDP negotiation timed out\n")
                self.send_error(504)
                return
            sdp, session_id, token, error = result
            if not sdp or not session_id or not token:
                self.send_error(422, error.decode(errors="replace") if error else "Missing SDK session")
                return
            self.send_response(201)
            self.send_header("Content-Type", "application/sdp")
            self.send_header("Location", "/session?" + urlencode({"id": session_id, "token": token}))
            self.end_headers()
            self.wfile.write(sdp)

        def do_DELETE(self):
            destination = urlsplit(self.path)
            args = parse_qs(destination.query)
            if destination.path != "/session" or set(args) != {"id", "token"}:
                self.send_error(404)
                return
            status = close(args["id"][0].encode(), args["token"][0].encode())
            self.send_response(200 if status == 0 else 404)
            self.end_headers()

    return http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)


def exchange(request, status):
    with urllib.request.urlopen(request, timeout=16) as response:
        assert response.status == status, response.status
        return response.read().decode(), response.headers.get("Location")


async def session(peer, transceiver, origin, endpoint):
    codecs = RTCRtpSender.getCapabilities("video").codecs
    transceiver.setCodecPreferences([codec for codec in codecs if codec.mimeType == "video/H264"])
    dtls = transceiver.sender.transport
    # A handshake with a fallback profile could pass on a libSRTP build without GCM.
    dtls._srtp_profiles = [SRTP_AEAD_AES_128_GCM]
    await peer.setLocalDescription(await peer.createOffer())
    request = urllib.request.Request(origin + endpoint, peer.localDescription.sdp.encode(),
                                     {"Content-Type": "application/sdp"}, method="POST")
    answer, location = await asyncio.to_thread(exchange, request, 201)
    assert location and location.startswith("/session?")
    await peer.setRemoteDescription(RTCSessionDescription(sdp=answer, type="answer"))
    return origin + location


def offset_sender_reports(sender, enabled):
    send = sender._send_rtcp

    async def send_reports(packets):
        if enabled.is_set():
            for packet in packets:
                if isinstance(packet, RtcpSrPacket):
                    packet.sender_info.ntp_timestamp += SENDER_CLOCK_OFFSET_SECONDS << 32
        else:
            packets = [packet for packet in packets if not isinstance(packet, RtcpSrPacket)]
        if packets:
            await send(packets)

    sender._send_rtcp = send_reports


async def verify(origin, first_media, adjusted_media, sender_reports):
    config = RTCConfiguration(iceServers=[])
    publisher, viewer = RTCPeerConnection(config), RTCPeerConnection(config)
    video = IncreasingLuma()
    locations = []
    try:
        push = publisher.addTransceiver(video, direction="sendonly")
        audio = publisher.addTransceiver(AudioStreamTrack(), direction="sendonly")
        for transceiver in (push, audio):
            offset_sender_reports(transceiver.sender, sender_reports)
        locations.append(await session(publisher, push, origin, "/whip"))
        for track, ready in first_media.items():
            assert await asyncio.to_thread(ready.wait, 10), f"WHIP {track} waited for a Sender Report"
        play = viewer.addTransceiver("video", direction="recvonly")
        locations.append(await session(viewer, play, origin, "/whep"))

        prev_pts = None
        for _ in range(20):
            image = await asyncio.wait_for(play.receiver.track.recv(), timeout=4)
            assert (image.width, image.height) == (64, 48)
            assert image.pts is not None
            if prev_pts is not None:
                assert 2900 <= image.pts - prev_pts <= 3100, (prev_pts, image.pts)
            prev_pts = image.pts
        profiles = [gcm_profile(track.sender.transport) for track in (push, play)]
        assert profiles == [b"SRTP_AEAD_AES_128_GCM"] * 2, profiles
        print("WHIP/WHEP: SRTP_AEAD_AES_128_GCM on both legs, 20 consecutive decoded H.264 frames", flush=True)

        # A distinct sender clock makes the change in callback timestamps observable.
        sender_reports.set()
        adjusted = await asyncio.gather(*(asyncio.to_thread(ready.wait, 5) for ready in adjusted_media.values()))
        missing = [track for track, ready in zip(adjusted_media, adjusted) if not ready]
        assert not missing, f"WHIP callback timestamps ignored Sender Reports: {', '.join(missing)}"
        print("WHIP: audio and video arrive before Sender Reports and adopt the sender clock afterwards", flush=True)
    finally:
        # Close WHEP before WHIP so the upstream source remains alive until playback stops.
        for address in reversed(locations):
            await asyncio.to_thread(exchange, urllib.request.Request(address, method="DELETE"), 200)
        await asyncio.gather(viewer.close(), publisher.close())


def main():
    root = Path(sys.argv[1]).resolve()
    library = {"win32": "bin/mk_api.dll", "darwin": "lib/libmk_api.dylib"}.get(sys.platform, "lib/libmk_api.so")
    sdk = c.CDLL(str(root / library))
    init = bind(sdk, "mk_env_init2", None, c.c_int, c.c_int, c.c_int, c.c_char_p,
                c.c_int, c.c_int, c.c_char_p, c.c_int, c.c_char_p, c.c_char_p)
    init(1, 2, 1, None, 0, 0, None, 0, None, None)
    defaults = bind(sdk, "mk_ini_default", c.c_void_p)()
    option = bind(sdk, "mk_ini_set_option_int", None, c.c_void_p, c.c_char_p, c.c_int)
    external_ip = bind(sdk, "mk_ini_set_option", None, c.c_void_p, c.c_char_p, c.c_char_p)
    external_ip(defaults, b"rtc.externIP", b"127.0.0.1")
    for flag in (b"enable_hls", b"enable_hls_fmp4", b"enable_mp4", b"enable_fmp4", b"enable_ts", b"enable_rtmp"):
        option(defaults, b"protocol." + flag, 0)
    start_rtc = bind(sdk, "mk_rtc_server_start", c.c_uint16, c.c_uint16)
    # An ephemeral UDP port can be unavailable for the matching Windows TCP listener.
    for _ in range(3 if sys.platform == "win32" else 1):
        port = start_rtc(0)
        if port:
            break
    assert port, "SDK WebRTC listener failed"
    for key in (b"rtc.port", b"rtc.tcpPort"):
        option(defaults, key, port)

    first_media = {track: threading.Event() for track in ("video", "audio")}
    adjusted_media = {track: threading.Event() for track in first_media}
    sender_reports = threading.Event()
    with signal_server(sdk, first_media, adjusted_media, sender_reports) as server:
        thread = threading.Thread(target=server.serve_forever)
        thread.start()
        try:
            # Keep ICE on loopback and use the SDK's DTLS 1.2 interoperability baseline.
            with patch("aioice.ice.get_host_addresses", return_value=["127.0.0.1"]), \
                 patch.object(RTCCertificate, "_create_ssl_context", dtls_1_2):
                origin = f"http://127.0.0.1:{server.server_port}"
                asyncio.run(asyncio.wait_for(verify(origin, first_media, adjusted_media, sender_reports), 55))
        finally:
            server.shutdown()
            thread.join()
            bind(sdk, "mk_stop_all_server", None)()
            synchronize = bind(sdk, "mk_sync_do", None, c.c_void_p, DRAIN, c.c_void_p)
            synchronize(bind(sdk, "mk_thread_from_pool", c.c_void_p)(), DRAIN(lambda _: None), None)


if __name__ == "__main__":
    main()
