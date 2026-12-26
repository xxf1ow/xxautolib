# Agent Note: 配方的生产依赖与消费依赖

Status: proposed

## 问题

ZLMediaKit 四个平台的 `mk_api` 已静态链接 OpenSSL 后端的 `libsrtp@2.8.3`。Windows x64 下游只请求 `zlmediakit@0629d2ad72cd` 时，当前包内依赖仍使 importer 准备 libSRTP，并执行其查找 OpenSSL 开发库的 adapter。缺少开发库的 Windows 10 消费环境因此在 CMake 配置阶段失败。生产 CI 已准备 OpenSSL，无法用该环境证明独立消费条件。直接消费静态 libSRTP 仍需要 OpenSSL 开发库。 [ZLMediaKit 配方](../../../../src/dependencies/zlmediakit/0629d2ad72cd/module.toml) · [libSRTP adapter](../../../../src/dependencies/libsrtp/2.8.3/autolib-import.cmake)

## 方案

新增公共配方字段 `build_depends`，表示只参与源码生产的直接包依赖。`depends` 表示同时参与生产和消费的直接包依赖。两个字段均为可选字符串数组，默认空，仅接受精确 `name@version`。两数组内及跨数组均禁止重复包名，同版本重复和同名不同版本都报错，诊断指出配方和冲突项。两个字段在配方公共层声明，平台覆盖不得改写。四个平台统一把 ZLMediaKit 的 `libsrtp@2.8.3` 移至 `build_depends`。

首批只迁移 ZLMediaKit。向下游交付后再处理 RealSense 与 OpenCV。

### 生产与消费

| 操作 | 使用的直接依赖 |
| --- | --- |
| 源码发现、平台资格、构建排序、CMake 查找前缀、CI 构建环境及缓存指纹 | `depends` 与 `build_depends` |
| 冻结安装 metadata、缓存归档的依赖头校验、导入和消费验证、Gitee 交付先后 | `depends` |

builder 在 `describe` 的模块对象中分别输出 `depends` 和 `build_depends` 数组。普通根 CMake 和 CI 使用同一有效配方。生产按声明顺序先取 `depends`，再取 `build_depends`，对每个被访问的包继续沿两类边遍历。沿用根闭包的缺包、环、同名不同版本和平台资格检查，报告依赖链。直接依赖的 CMake 和 pkg-config 查找路径按这个顺序注入，传递依赖仍由各包自己的生产配置处理。 [模块配方字段](../../../subsystems/module-recipes.md)

`prepare-consumption` 的依赖参数只来自当前模块的 `depends`，并在 `AUTOLIB_DEPENDENCIES` 冻结精确直接消费依赖。生产限定边即使指向还有公开依赖的包，消费闭包也从该边停止；同一包经另一条消费路径可达时仍正常进入闭包。installer 和 importer 沿用包内 CMake 头和全部身份检查。CI 对每个待缓存模块验证其自身 `depends` 闭包，验证阶段的系统依赖和传入消费入口的安装集合按此闭包准备。构建阶段的系统依赖仍按生产闭包准备。

### 缓存和发布资格

共享成品缓存的直接依赖指纹覆盖生产并集，并沿依赖指纹向上传递。`cache-prepare`、构建层、打包记录校验和 `sync-cache` 使用同一含义。恢复归档时另从计划中的 `depends` 传递归档期望依赖，按现有排序和身份规则校验包内头。`dependency_fingerprints` 的键表示生产输入集合，归档依赖头表示消费输入集合。生产依赖版本或指纹变化使引用者的缓存失效，任何既有公共构建输入的失效行为继续由现行规则决定。 [Release 成品缓存与独立 Gitee 精确同步](../../implemented/architecture/2026-11-09-release-cache-and-independent-gitee-sync.md)

`build_depends` 描述一条边，不改变被引用包本身的交付资格。普通根构建继续允许无 adapter 的合法配方。现有 CI 共享缓存和交付使用同一份可消费归档，继续要求有效根及其生产闭包内各项有可读 adapter，并依原有平台、验证和 `any-any` publisher 规则打包。因构建限定边被选中的包可以作为独立库交付，`libsrtp` 继续适用此规则。Gitee 按 `depends` 的递归消费关系等待交付确认，生产限定边只用于验证缓存是否来自当前生产输入。 [CI 自动发现与发布来源](../../implemented/architecture/2026-10-27-ci-discovery-and-release-sources.md)

### 已验收 SDK 的归档迁移

普通共享缓存继续拒绝不匹配的生产指纹或冻结依赖。普通安装复用继续校验冻结消费依赖，sentinel 仍按既有规则工作；需要从源码更新已有安装时使用新的构建目录和安装根。现有消费缓存按包内冻结信息工作，取新发布归档时使用新的消费缓存目录或由使用者刷新对应精确版本。迁移限定为本次已验收 ZLMediaKit 归档，在新 CI 工作目录执行一次。

Linux x64 使用生产提交 `e2b8cc469594764c70031fd493aafa9fc98ceb53` 的 109 验收归档，归档 SHA256 为 `5ee67e6f0cb476d31bda767ee7ef11de0669e9219e047dc84937c3bb1b92259d`。其他三平台以 run `51966367583` 的同平台验收归档为输入，固定生产提交、资产身份、大小和 SHA256，并记录同轮 libSRTP 的来源。先核对上述生产快照与当前 ZLMediaKit 和 libSRTP 的配方、补丁、固定来源、adapter 和平台配置。允许的配方差异只有依赖字段迁移；引擎的依赖接线改动由生产路径测试核对。 [109 验收输入](https://github.com/xxf1ow/xxautolib/actions/runs/51963522196/artifacts/17917288878) · [四平台生产与验证](https://github.com/xxf1ow/xxautolib/actions/runs/51966367583) · [正式交付记录](https://github.com/xxf1ow/xxautolib/actions/runs/51968437047)

复用已有的验收归档恢复和 `--accepted-install` 生产入口。针对固定输入，在隔离安装树校验完整旧消费头的包名、版本、平台和唯一冻结依赖 `libsrtp@2.8.3`，核对 adapter 正文后将依赖头更新为当前配方的消费集合。记录原归档校验值和主库摘要，保留其余文件。复用 `restored` 校验、原生消费验证和 builder 打包，缓存记录绑定实际归档及当前生产输入指纹。迁移只接受固定归档及预期旧消费头，输入不符则停止。 [验收归档生产入口](../../../../.github/workflows/build-platform.yml)

先准备并保留固定来源归档。待上传归档逐平台核对 `mk_api` 摘要，Windows 待上传归档另在独立消费作业通过正反两例。通过后使用现有缓存替换和 Gitee 同步入口交付已核验的归档。生产作业只选择 ZLMediaKit 及其构建闭包。

交付给已安装过同一版本的使用者时，先移走消费缓存中的 `zlmediakit/0629d2ad72cd`，再用原入口重新配置。确认实际准备的闭包只有 ZLMediaKit，随后链接并运行。

## 备选方案

**在 libSRTP 的 adapter 中把 OpenSSL 查找改为 `QUIET`。** 可绕过间接导入时的前置检查，但仍下载并加载静态 libSRTP，直接链接要到后续阶段才暴露缺少 OpenSSL 的问题，发布依赖也仍然错误。

**为每个使用方私有构建 libSRTP。** 可以让消费只取得 `mk_api`，但 ZLMediaKit 将失去已接入的独立包构建和缓存，其他同类依赖还需各写一套生产接线。

## 验收标准

1. 通过真实 `describe`、普通根 CMake 构建和独立导入测试混合依赖链。生产生成物包含两类直接依赖的顺序和查找前缀，消费访问仅含 `depends` 可达项。覆盖两字段重复、跨字段版本冲突、缺包、混合环、平台过滤和已有纯 `depends` 配方。
2. 用当前构建、共享缓存恢复和独立同步入口验证同一混合链。生产限定依赖变化使引用者失效，恢复仍按消费头校验，Gitee 可在仅缺生产限定包交付记录时交付已验证的使用方。消费限定范围和生产系统依赖范围分别可观察，独立选择 libSRTP 仍验证其消费要求。
3. 在独立 Windows x64 消费作业从干净目录导入待上传的 ZLMediaKit。作业只准备消费工具链和 SDK。根工程完成配置、链接、加载目标 `mk_api.dll` 并运行公开 API，核对实际消费闭包。使用相同查找环境的另一个工程直接请求并链接运输形态的 libSRTP，必须因缺少 OpenSSL 开发库而在配置时报错。这个负例同时证明环境隔离。
4. 四个平台保留既有 WHIP 推流到 WHEP 播放验证，以及 `ENABLE_MP4=ON` 和原有媒体补丁。各平台在迁移输入与最终归档之间核对 `mk_api` 主库 SHA256，Windows 记录 `mk_api.dll` 的迁移前后摘要。正式交付回下载后，Linux x64 `libmk_api.so` 与 109 验收版通过 `cmp` 和 SHA256 校验，预期摘要为 `9f6f6e86cc00bc959ae392b5bae987f9747283d00b5d27980a1b34ccdf20bf9e`。

## 风险

配方作者必须把下游仍需的链接库、运行库和公开头文件依赖保留在 `depends`。生产环境可能已安装依赖并掩盖漏声明，隔离的真实消费验证用于发现这类回归。迁移更新同版本的运输归档，已落盘的完整消费缓存仍可能使用旧依赖头。发布比对以实际回下载字节为准，仓库推送、远端构建和正式发布各按当前任务的授权执行。
