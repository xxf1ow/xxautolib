# ZLMediaKit C SDK

用 `autolib_import(TARGET app PRIVATE zlmediakit@0629d2ad72cd)` 链接 `autolib::zlmediakit`。安装包含 `mk_mediakit.h`、共享库 `mk_api` 和供应用接入 WHIP/WHEP 的会话接口。应用提供 HTTP 路由、监听配置和证书。

消费预编译 Windows SDK 时只需 ZLMediaKit 包和 C++ 工具链。若本地缓存已有同版本的旧交付，移走消费入口目录下的 `zlmediakit/0629d2ad72cd`，再用原入口重新配置以下载修正后的归档。

SDK 保留 WebRTC 音视频推流和播放、RTSP、RTMP、TLS，以及 HLS、HTTP-TS 和直播 FLV。上游通过 `ENABLE_MP4` 提供 RTMP 和 HTTP-FLV 所需的 AVC 与 HEVC 配置解析。使用 GStreamer 读写本地文件的应用可在 ZLMediaKit 运行配置中将 `protocol.enable_mp4`、`protocol.enable_fmp4` 和 `protocol.enable_hls_fmp4` 设为 `0`。配方关闭 SRT、WebRTC DataChannel、独立 RTP/PS 代理及依赖它的 `talk` 对讲插件。

## 构建依赖

四个平台都将生产依赖 `libsrtp@2.8.3` 静态链接进 `mk_api`。该库使用 OpenSSL 后端并提供 AES-GCM。Linux 使用 `libssl-dev`，运行时加载对应的 OpenSSL 动态库。macOS 使用 Homebrew `openssl@4` 静态库。存在多个 OpenSSL 版本时，通过 `OPENSSL_ROOT_DIR` 选择目标版本。

Windows 构建需要使用动态 CRT 的 x64 OpenSSL 静态库，例如用 vcpkg 的 `x64-windows-static-md` triplet 搭配 v142。通过 `OPENSSL_ROOT_DIR` 提供安装前缀。运行时将包内 `bin` 加入 DLL 搜索路径。

SDK 的源码构建、安装与消费流程见[开发指南](../../../docs/development.md)。
