# Agent Note: Windows v142 发布基线与 FFmpeg 8.1.4

Status: implemented

## 问题

Windows 使用 v143 构建和发布，下游的 VS 2019 工程在导入阶段被 MSVC 19.44 门槛拒绝。Windows x64 的生产、验证和交付需要覆盖 VS 2019 16.11。FFmpeg 8.1.3 和 8.1.4 的 LucasArts SANM 解码器在 MSVC 19.29.30159 的 Release 优化下达到 120 秒检测上限。现有 OpenCV 和 GStreamer 的媒体功能没有 SANM 需求。Windows CI 已验证 FFmpeg 8.1.4 关闭 SANM 后能在同一编译器上以 `/O2` 完成编译和安装。 [消费工具链决定](../../implemented/architecture/2026-11-22-consumer-toolchain-baselines.md) · [FFmpeg 诊断证据](https://github.com/xxf1ow/xxautolib/actions/runs/46908724289)

## 决定

### Windows 工具链

Windows CI 沿用 `windows-2022`、仓库固定 CMake 3.31.12、`Visual Studio 17 2022`、x64、Release 和动态 CRT `/MD`，使用工具集 `v142,host=x64`。准备步骤从同一个 VS 2022 实例运行 `vcvarsall.bat amd64 -vcvars_ver=14.29`，记录实际编译器路径和 19.29 版本。普通生产目标、CMake 子项目、FFmpeg 及 Windows 消费验证沿用这组选型。GStreamer 的 Meson、vcpkg 目标端口和本机构建的 pkgconf 使用同一实例和 v142。

公共 `autolib_import()` 的 Windows MSVC 消费最低版本为 19.29。原生 MSVC 按活动编译器版本判断，面向 MSVC ABI 的 Clang 按 CMake 检出的兼容版本判断。低于门槛的 C/C++ 工程在启动 importer 和读取缓存前失败。Linux 和 macOS 保留各自生产与消费基线。 [CI 基准](../../implemented/architecture/2026-10-20-ci-system.md#环境与-abi) · [MSVC 二进制兼容条件](https://learn.microsoft.com/en-us/cpp/porting/binary-compat-2015-2017#restrictions-on-binary-compatibility)

### FFmpeg 及媒体依赖

FFmpeg 使用 `ffmpeg@8.1.4` 作为唯一源码版本及 latest。四个平台使用同一官方归档及 SHA256，并通过 `--disable-decoder=sanm` 关闭 SANM 解码。保留 OpenCV 和 GStreamer 已使用的共享组件、LGPL 配置、开发文件及媒体功能。FFmpeg 8.1.3 从源码和发布目录移除。

OpenCV 4.14.0 和 GStreamer 1.28.9 的源码直接依赖统一指向 8.1.4。精确依赖在同一包版本的各平台上共享。四个平台重建 FFmpeg、OpenCV 和 GStreamer，ViSP 随 OpenCV 的依赖指纹变化重建。 [配方依赖规则](../../../subsystems/module-recipes.md#平台与覆盖) · [OpenCV 媒体验收](../../implemented/architecture/2026-11-20-ffmpeg-opencv-videoio.md#验证) · [GStreamer 媒体验收](../../proposed/architecture/2026-11-21-gstreamer-1.28.9-delivery.md)

### 全量重建和正式发布

同一次 `Representative releases` 运行在 Windows 选择全部模块，并在 Linux 和 macOS 选择 FFmpeg、OpenCV、GStreamer 和 ViSP 及其精确依赖。使用同一个计划和现有缓存重建受影响的包。平台无关包使用既有通用缓存。两个 Windows ONNX Runtime 版本使用配方固定的预编译归档，并用 v142 做真实编译、链接和运行。Windows 1.24.4 使用 sherpa-onnx 维护者的同版本 x64 `/MD` 归档，微软原归档已无法下载。用 v142 验证依赖 ONNX Runtime 1.28.2 的 sherpa-onnx。上游源码或归档的兼容问题以包名、版本和实际失败证据交由用户决定。 [维护者发行版](https://github.com/csukuangfj/onnxruntime-libs/releases/tag/v1.24.4)

全部选定平台完成构建和验证后，自动触发 `Synchronize Gitee`。同步依据同一源码快照清理 8.1.3 的归档和元数据，并使用 8.1.4 修复 FFmpeg 的 Gitee latest。核对 Windows 资产、四个平台的媒体包及其精确依赖和公开的 `autolib.cmake`。用 `windows_download_modules` 在全新目录通过公开入口完成 Windows v142 下载、链接和运行验收。已有本地缓存由使用者保管，迁移时使用新的入口与缓存目录。 [重建与同步规则](../../implemented/architecture/2026-11-09-release-cache-and-independent-gitee-sync.md) · [下载验收](../../../testing.md#release-下载验证)

## 备选方案

**继续使用 FFmpeg 8.1.3。** 关闭 SANM 也能移除该版本的超时源文件。正式配方采用同系列的 8.1.4，保留 OpenCV 4.14.0 使用的接口，并纳入上游补丁。FFmpeg 9.x 移除了 OpenCV 4.14.0 直接访问的 `AVCodec` 字段，需另做源码适配。 [FFmpeg 版本差异](https://github.com/FFmpeg/FFmpeg/compare/n8.1.3...n8.1.4) · [OpenCV 适配](https://github.com/opencv/opencv/pull/30513)

**使用 VS 2026 配合 v142。** 该组合需要更新 Windows 的 CMake 和生成器。现有 Windows 镜像、VS 2022 和 CMake 已通过 FFmpeg 8.1.4 的 v142 原生编译，沿用它们只改变本次所需的工具集及其配置。

## 验证

- 全量计划中的 Windows 源码包实际以 v142 重建，验证过程观察到 MSVC 19.29，且 Windows 消费验收使用 v142。代表场景另用面向 MSVC ABI 的 clang-cl 完成实际链接和运行。
- Windows FFmpeg 8.1.4 以 `/O2` 完成编译和安装。四个平台关闭 SANM 解码，媒体闭包通过 FFmpeg、OpenCV、GStreamer 和 ViSP 现有验收。两个 Windows ONNX Runtime 版本及 sherpa-onnx 通过 v142 消费验收。
- Gitee 的 Windows 资产与全量计划的版本和摘要一致。公开入口采用 19.29 门槛，Gitee 的 FFmpeg latest 为 8.1.4，8.1.3 的归档和下载记录已清理。全新 Windows 缓存通过公开入口完成代表包消费，核实媒体依赖使用 8.1.4。

## 影响

现有同步按依赖顺序逐项替换公开资产，其间可能同时存在新旧成品。入口需要至少一个 importer 归档实际更新才会随同步上传。切换以同步结束后的资产、入口和真实下载结果验收。若包或入口无法交付，报告具体缺口及日志，再决定受影响部分的最小修复。
