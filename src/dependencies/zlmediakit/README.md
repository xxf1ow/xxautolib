# ZLMediaKit C SDK

用 `autolib_import(TARGET app PRIVATE zlmediakit@0629d2ad72cd)` 链接 `autolib::zlmediakit`。安装包含 `mk_mediakit.h`、共享库 `mk_api` 和供应用接入 WHIP/WHEP 的会话接口。应用提供 HTTP 路由、监听配置和证书。

SDK 保留 WebRTC 音视频推流和播放、RTSP、RTMP、TLS，以及 HLS、HTTP-TS 和直播 FLV。上游通过 `ENABLE_MP4` 提供 RTMP 和 HTTP-FLV 所需的 AVC 与 HEVC 配置解析。使用 GStreamer 读写本地文件的应用可在 ZLMediaKit 运行配置中将 `protocol.enable_mp4`、`protocol.enable_fmp4` 和 `protocol.enable_hls_fmp4` 设为 `0`。配方关闭 SRT、WebRTC DataChannel、独立 RTP/PS 代理及依赖它的 `talk` 对讲插件。

## 构建依赖

构建需要 OpenSSL 和提供 `srtp2/srtp.h` 的 libsrtp 2。Linux 使用 `libssl-dev` 和 `libsrtp2-dev`。macOS 使用 Homebrew 的 `srtp` 及其 OpenSSL 依赖。使用自定义安装时，在运行根 CMake 的进程环境中设置 `CMAKE_PREFIX_PATH`，指向对应安装前缀。存在多个 OpenSSL 版本时，可用 `OPENSSL_ROOT_DIR` 环境变量选择与 libsrtp 匹配的版本。

Windows 构建需要预装 x64 OpenSSL 和启用 OpenSSL 的 libsrtp 2 静态库。使用与构建工具链匹配的动态 CRT，例如 vcpkg 的 `x64-windows-static-md` triplet 搭配 v142，并在进程环境的 `CMAKE_PREFIX_PATH` 中提供依赖前缀。运行时从 SDK 启用的 DLL 搜索路径加载包内 `bin/mk_api.dll`。Linux 和 macOS 的动态依赖由运行环境提供。

SDK 的源码构建、安装与消费流程见[开发指南](../../../docs/development.md)。
