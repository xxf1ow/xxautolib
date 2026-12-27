# Agent Note: 配方的生产依赖与消费依赖

Status: implemented

## 问题

`zlmediakit@0629d2ad72cd` 的 `mk_api` 在四个平台都静态链接 OpenSSL 后端的 `libsrtp@2.8.3`。包内消费头列出 libSRTP 时，下游导入 SDK 会执行 libSRTP adapter，Windows 10 x64 因缺少 OpenSSL 开发库而配置失败。生产 CI 已准备 OpenSSL，无法覆盖这类消费环境。 [ZLMediaKit 配方](../../../../src/dependencies/zlmediakit/0629d2ad72cd/module.toml) · [libSRTP adapter](../../../../src/dependencies/libsrtp/2.8.3/autolib-import.cmake)

## 决定

`depends` 同时参与生产与消费，`build_depends` 只参与生产。两个字段都在配方公共层声明，接受精确的直接依赖 `name@version`，默认空。数组内和两数组之间的重复包名均报错。ZLMediaKit 的 `libsrtp@2.8.3` 是生产依赖。直接链接 libSRTP 仍需要 OpenSSL 开发库。

### 生产与消费

| 操作 | 使用的直接依赖 |
| --- | --- |
| 源码发现、平台资格、构建排序、CMake 查找前缀、CI 构建环境及缓存指纹 | `depends` 与 `build_depends` |
| 冻结安装 metadata、缓存归档的依赖头校验、导入和消费验证、Gitee 交付先后 | `depends` |

builder 在 `describe` 的模块对象中分别输出 `depends` 和 `build_depends` 数组。普通根 CMake 和 CI 使用同一有效配方。生产按声明顺序先取 `depends`，再取 `build_depends`，对每个被访问的包继续沿两类边遍历。沿用根闭包的缺包、环、同名不同版本和平台资格检查，报告依赖链。直接依赖的 CMake 和 pkg-config 查找路径按这个顺序注入，传递依赖仍由各包自己的生产配置处理。 [模块配方字段](../../../subsystems/module-recipes.md)

`prepare-consumption` 的依赖参数只来自当前模块的 `depends`，并在 `AUTOLIB_DEPENDENCIES` 冻结精确直接消费依赖。生产限定边即使指向还有公开依赖的包，消费闭包也从该边停止；同一包经另一条消费路径可达时仍正常进入闭包。installer 和 importer 沿用包内 CMake 头和全部身份检查。CI 对每个待缓存模块验证其自身 `depends` 闭包，验证阶段的系统依赖和传入消费入口的安装集合按此闭包准备。构建阶段的系统依赖仍按生产闭包准备。

### 缓存和发布资格

共享成品缓存的直接依赖指纹覆盖生产并集，并沿依赖指纹向上传递。`cache-prepare`、构建层、打包记录校验和 `sync-cache` 使用同一含义。恢复归档时另从计划中的 `depends` 传递归档期望依赖，按现有排序和身份规则校验包内头。`dependency_fingerprints` 的键表示生产输入集合，归档依赖头表示消费输入集合。生产依赖版本或指纹变化使引用者的缓存失效，任何既有公共构建输入的失效行为继续由现行规则决定。 [Release 成品缓存与独立 Gitee 精确同步](2026-11-09-release-cache-and-independent-gitee-sync.md)

被引用包的交付资格由其 adapter、有效平台及验证结果决定。普通根构建允许无 adapter 的合法配方。现有 CI 共享缓存和交付使用同一份可消费归档，继续要求有效根及其生产闭包内各项有可读 adapter，并依原有平台、验证和 `any-any` publisher 规则打包。因构建限定边被选中的包可以作为独立库交付，`libsrtp` 继续适用此规则。Gitee 按 `depends` 的递归消费关系等待交付确认，生产限定边只用于验证缓存是否来自当前生产输入。 [CI 自动发现与发布来源](2026-10-27-ci-discovery-and-release-sources.md)

### 验收归档的交付

验收归档迁移校验固定原归档摘要、配方输入、包身份和原依赖头，只改隔离安装树内的消费依赖头。CI 通过 `restored` 校验、原生消费和 builder 打包，逐平台核对 `mk_api` 摘要。Windows 独立作业验证暂存的同一份归档。通过后 CI 使用原有缓存接口入库，Gitee 同步交付已核验的归档。固定输入和待入库归档保存在该次 Actions 的暂存产物中。 [验收归档生产入口](../../../../.github/workflows/build-platform.yml)

Linux x64 使用生产提交 `e2b8cc469594764c70031fd493aafa9fc98ceb53` 的 109 验收归档，原归档 SHA256 为 `5ee67e6f0cb476d31bda767ee7ef11de0669e9219e047dc84937c3bb1b92259d`。其余三平台使用 run `51966367583` 的同平台验收归档及同轮 libSRTP。 [109 验收输入](https://github.com/xxf1ow/xxautolib/actions/runs/51963522196/artifacts/17917288878) · [原四平台生产与验证](https://github.com/xxf1ow/xxautolib/actions/runs/51966367583)

## 备选方案

**在 libSRTP 的 adapter 中把 OpenSSL 查找改为 `QUIET`。** 可绕过间接导入时的前置检查，但仍下载并加载静态 libSRTP，直接链接要到后续阶段才暴露缺少 OpenSSL 的问题，发布依赖也仍然错误。

**为每个使用方私有构建 libSRTP。** 可以让消费只取得 `mk_api`，但 ZLMediaKit 将失去已接入的独立包构建和缓存，其他同类依赖还需各写一套生产接线。

## 验证

受控 Go 与 Gitee 测试覆盖普通根构建、混合依赖的发现和校验、沿生产依赖的缓存失效、按消费头恢复归档，以及 Gitee 在缺少生产限定包交付记录时仍交付使用方。

提交 `29ff918d20d4ea72221253100bf6c1ab285a8d1b` 的四个平台均通过 WHIP → WHEP，协商 `SRTP_AEAD_AES_128_GCM` 并连续解码 20 帧 H.264。独立 Windows x64 作业只在 SDK 根内查找开发依赖。ZLMediaKit 完成配置、链接、加载包内 `mk_api.dll` 和公开 API 调用，消费闭包仅含 ZLMediaKit。单独导入 libSRTP 因缺少 OpenSSL Crypto 库和头文件在配置时报错。 [四平台 Actions](https://github.com/xxf1ow/xxautolib/actions/runs/52050722538) · [Windows 独立消费](https://github.com/xxf1ow/xxautolib/actions/runs/52050722538/job/160942890593)

Gitee 同步提交为 `e3a9a639a3167dc95ecdfbced56d85b4e0e999d5`，四个平台的 ZLMediaKit 归档摘要与 Actions 入库记录一致。回下载的 Linux x64 和 Windows x64 归档消费头均为空。Linux x64 的 `libmk_api.so` 与 109 验收版通过 `cmp` 和 SHA256 校验，摘要为 `9f6f6e86cc00bc959ae392b5bae987f9747283d00b5d27980a1b34ccdf20bf9e`。Windows x64 的 `mk_api.dll` 与验收原件的 SHA256 同为 `30f4f26499f18f7428ea3c1dd268d3a684df6bf693c1f42d7be8c78193c6686f`。 [Gitee 同步](https://github.com/xxf1ow/xxautolib/actions/runs/52051944389) · [Gitee Release](https://gitee.com/xxf1ow/autolib-release/releases/tag/autolib-release)

## 影响

配方作者将下游仍需的链接库、运行库和公开头文件依赖留在 `depends`。对已缓存同版本 ZLMediaKit 的下游，按 [SDK 使用说明](../../../../src/dependencies/zlmediakit/README.md)刷新精确版本并重新配置。独立 Windows 证据来自 CI runner，实际 `comp-windows` 工程由下游按原入口验收。
