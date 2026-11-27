---
title: 构建与发布
description: 为每个平台打包应用、生成安装程序、签名与公证，发布到 GitHub，并把它嵌入其他应用。
group: 工具链
order: 22
---

## 构建

```sh
nsgo build
```

`build` 为 `nsgo.yaml` 列出的每个目标写出精简的发布包，放在 `dist/<name>-<version>-<target>`：`.app`、`.ipa`、`.apk`、Windows 和 Linux 的目录，或一个网站，网站页面会在 `import()` 执行时才获取它指定的 TSX 模块。`-target` 替换目标列表，`all` 表示所有只需 Go 和 Xcode 的目标；安装 Android NDK 后可再加上 `android_x64`；`miniprogram` 构建全部[小程序](#小程序)，也可单独指定 `miniprogram_wechat`、`miniprogram_qq`、`miniprogram_alipay` 或 `miniprogram_douyin`；`harmonyos` 构建[鸿蒙](#鸿蒙)预览版。`-run` 启动为本机构建的包，或把它安装到 `-device` 选中的 iPhone、模拟器或 Android 设备上。

所有要交付出去的东西都在 `dist/releases`，只需看这一个目录：

| `dist/releases` 中 | 内容 |
| --- | --- |
| `*.dmg`、`*-setup.exe`、`*.deb`、`*.pkg.tar.gz`、`*.AppImage` | macOS、Windows 和 Linux 的[安装程序](#安装程序) |
| `*.AppImage.zsync` | AppImageUpdate 和兼容启动器使用的差量更新控制文件 |
| `*-ios.ipa`、`*-tvos.ipa`、`*-watchos.ipa`、`*.apk` | iOS、tvOS、watchOS 和 Android 的包，用于商店或设备 |
| `*.pkg`、`*.msix`、`*.aab`、`*.flatpak`、`*.tar.gz` 和 `flatpak/` | `store` 构建的[商店包](#商店包) |
| `install.sh`、`install.ps1` | 从 [GitHub Releases](#发布到-github) 安装应用的脚本 |
| `appcast-<目标>.xml` | [自动更新](#自动更新)的应用读取的更新源 |
| `homebrew/<name>.rb`、`winget/` | direct 发布的 [Homebrew cask 与 winget 清单](#渠道) |
| `*-web.zip` | 网站，解压后原样部署即可 |
| `miniprogram/<平台>/` | 各小程序的项目，用对应开发者工具上传 |

每个文件都命名为 `<name>-<version>-<系统>-<架构>`，例如 `hello-1.2.0-windows-x64-setup.exe`，方便用户在 Release 页面找到自己系统的文件；每个文件旁都有 `.sha256`。构建其他版本时会先清空该目录；同一版本的构建（包括在其他机器上的）会往里追加。模拟器的包留在各自的 `dist/<name>-<version>-<target>` 目录中。

比原始模块更小时，网站会包含 `.wasm.br` 和 `.wasm.gz`。在支持预压缩的服务器上启用它，从原有的 `.wasm` URL 提供压缩模块，并设置 `Content-Type: application/wasm`、相应的 `Content-Encoding` 和 `Vary: Accept-Encoding`。原始模块可以部署到任何静态服务器。

### Web 存储

浏览器默认使用 `localStorage`，应用配额仍为 5 MiB。在 `nsgo.yaml` 中将 `web.storage` 设为 `indexeddb` 可将应用配额提高到 64 MiB，但仍受浏览器自身配额和存储策略限制。此配置对独立页面及通过 Web 加载器嵌入的应用均生效。

```yaml
web:
  storage: indexeddb
```

数据与页面的来源和应用 ID 绑定。切换后端不会迁移数据，旧后端仍保留原条目。如何处理读写错误，参见[存储](services.md#存储)。

## Terminal

在交互式终端中执行 `nsgo dev -target tui`，即可运行应用。`nsgo test -target tui` 通过 `nsgotest.Main` 在终端中运行测试，每个测试进程只打开一个应用。终端决定视口大小，每格对应 8×16 个布局点。应用显式选择自己的样式，组件保留通常的形态和尺寸。`examples/tui` 演示了输入框、按钮、快捷键和尺寸变化。

通过 `nsgo build -target tui_macos_arm64` 构建控制台程序，也可以选择 `tui_macos_x64`、`tui_windows_arm64`、`tui_windows_x64`、`tui_linux_arm64` 或 `tui_linux_x64`。构建和检查时，`tui` 组包含全部六个目标，`all` 也包含它们。各输出目录包含可执行文件和资源，不生成图形安装器；六个目标都只需要 Go；唯一的例外是链接了声明 macOS 库的包的 macOS 终端构建：在 Mac 上会对这些库做临时（ad hoc）签名，在其他主机上则按发布时的原样打包，因此 arm64 库必须已经签过名。

后端支持单元格文字、背景、实线边框、裁剪、滚动、焦点和文本编辑，使用终端的字体和颜色。在 Mac 上也以 Control 作为 `mod`。Ctrl+C 在编辑器中复制，在没有快捷键或编辑器接收时退出。带括号粘贴只插入文字，不触发快捷键；剪贴板只在进程内共享。画布、图像、媒体、原生托管组件、系统菜单和提示框、动画、缩放、双向文字塑形、头部或中部省略以及系统剪贴板桥接仍未实现。`base/terminal` 仍是图形应用中嵌入的终端控件。

`nsgo dev` 占用终端期间，工具和应用的诊断输出写入 `.nsgo/tui.log`。退出会恢复屏幕、光标和终端模式。终端测试截图使用固定字体栅格化单元格，不截取模拟器的实际字体；固定字体缺少的 Unicode 字形应通过文字断言验证。

## nsgo.yaml

`nsgo` 会拒绝此文件中的未知键，包括各配置段中拼写错误的键。`apple.info` 和 `macos.entitlements` 等自由格式映射仍可使用平台专属的键。

使用 Go 编写的工具可以通过 `github.com/nsgo-dev/nsgo/project` 以与 `nsgo build` 一致的模式、校验和默认值读取 `nsgo.yaml`：`project.Load(dir)` 将文件严格解码为 `*project.Config`，相对 `dir` 解析 `Build.Output`（默认为 `dist`）等路径，且不发起任何网络或 Git 调用；`(*project.Config).Channel()` 返回实际生效的分发渠道（`updates.channel`，未设置且配置了 `updates.key` 时为 `direct`，否则为 `none`）。

```yaml
name: Hello
id: dev.example.hello   # 应用的 ID；省略时为 dev.nsgo. 加上 name 中的字母和数字
version: 0.1.0
build_number: 1         # CFBundleVersion 和 Android 的 versionCode；省略时由 version 推出
# copyright: © 2026 Example  # Windows 可执行文件的详细信息和安装程序，以及 macOS 的“关于”面板
# appearance: dark      # 无论系统设置如何，都使用 light 或 dark
# theme: theme.json     # TSX 应用的主题：NSGo 的主题或 shadcn/ui 主题
# i18n: { dir: locales, source: en, coverage: warn }  # coverage: off 关闭依赖文案的翻译覆盖率警告
icon:
  apple: assets/AppIcon.icon  # macOS、iOS 和 watchOS，或仅用于 macOS 的 .icns
  windows: assets/IconWindows.png  # 可选的 Windows 图标
  linux: assets/IconLinux.png      # 可选的 Linux 图标
  png: assets/Icon.png        # 其他所有目标
  tvos: assets/AppIconTV.brandassets  # Apple TV 的分层图标和顶部横幅，或一张宽图
  watchos: assets/AppIconWatch.icon   # Apple Watch 自己的图标，按圆形绘制，或一张方图
  android:
    png: assets/IconAndroid.png  # 可选位图，也可不配置自适应层
    foreground: assets/IconForeground.png  # Android 自适应图标：432 像素，标志放在中央 264 像素内
    background: "#1F1F1F"                 # 颜色或方形 PNG
    monochrome: assets/IconMonochrome.png  # 可选：Android 13 主题图标着色的形状
dev:
  target: native        # native、web、ios、ios_simulator、tvos、tvos_simulator、watchos、watchos_simulator、android、harmonyos 或 miniprogram_<平台>
  hot_reload: true      # false 时只构建一次，不监听文件
  # icon: { png: assets/Icon-dev.png }  # 在 dev 构建中替换 icon 的文件；默认取 assets/*-dev.*
build:
  output: dist
  tags: []              # 应用每次构建、测试和检查都使用的 Go 构建标签，例如 timetzdata
  release_tags: [release]  # 发布构建额外使用的 Go 构建标签
  ldflags: []           # 应用自己的链接器参数，例如 -X main.releaseDate=2026-11-17
  open: false           # true 时构建后打开输出目录
  installers: true      # false 时不生成磁盘映像、Windows 安装程序和 Linux 软件包
  # skip_installers: [macos]  # 不生成所列桌面系统的安装程序
  jobs: 0               # 同时构建的目标数；0 为 CPU 数的一半，1 为逐个构建
  targets: [macos_arm64, macos_x64, windows_arm64, windows_x64, linux_arm64, linux_x64, ios, ios_simulator, tvos, tvos_simulator, watchos, watchos_simulator, android_arm64, web]
# apple: { sign_in_with_apple: true }  # 「通过 Apple 登录」的授权，用于 iOS、tvOS 和 Mac App Store 构建
# apple: { purchases: true }  # App 内购买所经由的 StoreKit 库，放进 macOS、iOS 和 tvOS 包
# apple: { privacy: { accessed_apis: { NSPrivacyAccessedAPICategoryDiskSpace: [E174.1] }, tracking: false } }  # 向 PrivacyInfo.xcprivacy 添加应用使用的 API 和跟踪声明
# apple: { requires_full_screen: false }  # 让 iPad 在分屏、侧拉和台前调度中运行 App，支持全部四种方向
# apple: { orientations: [portrait, landscape_left] }  # 全屏 App 在 iPad 上支持的方向
# apple: { multiple_scenes: true }  # 允许在 iPad 上打开 App 的多个窗口，每个窗口显示主视图并有各自的状态
# apple: { info: { UIBackgroundModes: [audio] } }  # iOS 画中画的后台播放模式
# android: { permissions: [REQUEST_INSTALL_PACKAGES] }  # 运行时所需之外的清单权限
# android: { recording: true }  # microphone.RecordWAV 录音所用的麦克风服务，连同 RECORD_AUDIO、前台服务权限和 POST_NOTIFICATIONS；从 Android 13 起 RecordWAV 会一并申请后者以显示录音通知，用户拒绝时照常录音
# android: { background_downloads: true }  # cx.Download 使用的 dataSync 前台服务
# android: { data_sync: true }  # mobile.StartDataSync 使用的通用 dataSync 前台服务
# android: { background_motion: true }  # 显式启用限时运动 shortService，流还需通知标题
# android: { loopback_cleartext: true }  # 允许 APK 和 App Bundle 通过明文 HTTP 访问回环地址
# windows: { command_line: true }  # 添加 <name>.com 控制台伴侣，把参数和标准流转给 <name>.exe；store 构建不含
# windows: { publisher: Example Ltd }  # Windows 可执行文件的详细信息、安装程序和卸载项显示的发布者；省略时为 windows.store.publisher_name
# linux: { maintainer: "Jane Doe <jane@example.com>" }  # Linux 软件包的维护者，省略时为应用名
# linux: { categories: [Office, Dictionary] }  # 应用桌面入口的 freedesktop 菜单分类，至少有一个 Office、Utility、Game 这样的主分类，否则菜单把它归到“其他”；自定义分类以 X- 开头
# linux: { depends: { deb: [gstreamer1.0-plugins-good], arch: [gst-plugins-good] }, recommends: { deb: [gstreamer1.0-libav], arch: ["gst-libav: H.264 and AAC video"] } }  # .deb 和 Arch 软件包在 GTK 4 和 WebKitGTK 6 之外还依赖和推荐的包，按 dpkg 或 pacman 的写法填写
# release: { github: me/hello }  # 安装脚本和自动更新从其 Releases 安装的 GitHub 仓库，省略时取 Git 远程 origin 的；tag_prefix 默认为 v
# updates: { key: <公钥> }  # 应用按平台和渠道更新的方式，见“自动更新”
# store: { dir: store }     # 商店列表目录（按语言存放的 YAML 和 Markdown）
# registries: { "@acme": https://nsgo.acme.example/registry.yaml, "@team": tools/registry.yaml }  # 供 nsgo add @名称/条目 使用的自定义注册表
# miniprogram: { appid: { wechat: wx0123456789abcdef, alipay: "2021000000000000" }, custom_navigation: false }  # 小程序的设置
```

只写操作系统名的目标表示它的全部架构（`windows` 即 `windows_arm64` 和 `windows_x64`；`android` 仅表示 `android_arm64`，因 x86_64 构建需要 NDK），可用于 `targets`、`nsgo build -target` 和 `nsgo check -target`。需要写入或检查 `targets` 的工具可以通过 `github.com/nsgo-dev/nsgo/targets` 共用工具自己的目标表：`targets.Names()` 列出所有可接受的名字，`targets.Expand` 按 `nsgo build` 的方式展开 `all`、`tui`、`miniprogram` 和裸操作系统名。`macos_universal` 不在 `macos` 和 `all` 之内：它构建 macOS 的两种架构并合成一个应用（库和小组件也一并合成）。Steam 渠道使用合成后的应用包。安装器构建会生成一个磁盘映像，直接分发渠道还会生成一份 Sparkle feed。`nsgo test -target` 也接受测试实际运行的那个架构的名字：桌面系统是本机的架构，Android 是 `arm64`。所以在 x64 的 Windows 机器上 `windows_x64` 即 `windows` 目标；目标不在其上运行的架构会被拒绝，并提示应使用的名字。

命令行参数会替换同名的值，例如 `-target`、`-version` 或 `-output`；`-h` 列出全部参数。

`build.ldflags` 是应用自己的链接器参数，每一项按 go build 的 `-ldflags` 的写法书写，例如 `-X main.releaseDate=2026-11-17` 或 `-X 'main.channel=beta builds'`。链接应用的每次构建都会使用它们：`dev` 及其每次重新加载、`build`（包括 `-embed`）和 `test`（包括 `-target`），覆盖所有目标。`build` 和 `test` 的 `-ldflags` 会追加到其后而不是替换它们，需要多个值时可以重复使用。它们排在工具自己的 `-X` 参数之前，而链接器以同一变量的最后一个值为准，因此 `core.App` 中的名称、ID 和版本始终取自 `nsgo.yaml`。工具会给 go 传入自己的 `-ldflags`，它会替换 `GOFLAGS` 中的 `-ldflags`，所以链接器参数应写在这里；无窗口 `test` 中写在目录之后的 `-ldflags` 属于 go test，会替换它们全部。

工具为应用运行的每个 go 命令都使用 `build.tags`：`dev` 及其每次重新加载、`build`（包括 `-embed`）、`test`（包括 `-target`）和 `check`，覆盖所有目标。NSGo 自己的标签（例如 `dev` 中的 `nsgodev`、目标测试中的 `nsgotest`）会加在它们之后，`GOFLAGS` 中 `-tags` 的标签也会合并进来，而不是被替换；`GOFLAGS` 的其余选项照常生效。

`build.release_tags` 在 `nsgo build -release`（也可同时使用 `-embed`）以及 `store` 或 `steam` 渠道构建时追加到 `build.tags`；渠道可通过 `-channel` 或 `updates.channel` 指定。不使用这些渠道的普通构建、`nsgo dev`（即使指定 `-release`）和 `nsgo test` 都不会追加这些标签。`nsgo check` 会针对本机或每个指定目标分别运行两次 `go vet`，一次使用额外标签，一次不使用。两个列表都要求每项只写一个 Go 构建标签。

发布 Go 应用产物时不会重新构建。直接分发请先运行 `nsgo build -release`；商店分发请先使用相应渠道构建。`nsgo publish` 生成签名 TSX 包时不编译 Go。

`apple.info.LSMinimumSystemVersion` 提高 macOS 包的最低系统版本，`apple.info.MinimumOSVersion` 则提高所选 iOS、tvOS 或 watchOS 包的最低版本。用带引号的版本字符串，如 `"14.2"`、`"18.0"`，包含一到三个数字部分。运行时最低要求是 macOS 13.0（Go 1.27）、iOS 15.0、tvOS 17.0、watchOS 26.0；低于要求或格式错误会报错。移动平台共用的键必须满足每个所选目标，轻 App 仍用自己的 `app_clip.minimum`。这些值用于包元数据、图标编译、签名项目和应用链接；嵌入式 iOS 框架也采用它们，Mac Catalyst 至少为 16.0，以满足 Go 的 macOS 13 要求。

`icon.windows` 与 `icon.linux` 分别指定用于应用包、安装程序和商店图标的正方形 PNG。默认读取 `assets/IconWindows.png`、`assets/IconLinux.png`，再回退到 `icon.png`；`dev.icon` 接受相同设置和带 `-dev` 的默认文件。`icon.android.png` 独立指定 Android 位图，也可以不配置自适应层。其他目标仍使用共享的 `icon.png` 回退。

macOS 上的 Icon Composer `.icon` 需要 Xcode 26 或更新版本。使用较旧的 Xcode 时，NSGo 优先使用同名的 `.icns`，再回退到所选的 `icon.png`（`dev` 有 `Icon-dev.png` 时使用它），并提示分层图标不可用。

Apple TV 的图标不是方形，而是一张分层卡片：`tvos` 取 Xcode 的 `.brandassets`（其中的 `App Icon` 堆栈和顶部横幅），或一张如 1280×768 的宽图，工具用它的边缘色铺底、让图铺满卡片，并居中生成顶部横幅；两者都没有时，`png` 按卡片高度的四分之三居中。Apple Watch 会把图标裁成圆形，所以 `watchos` 取按 watchOS 圆形绘制的 `.icon` 或一张方图；没有它时依次用 `apple` 和 `png`。两者与 `apple`、`png` 一样默认取 `assets/AppIconTV.*` 和 `assets/AppIconWatch.*`。

在 Android 上，`icon.android.foreground` 与 `background` 让启动图标成为自适应图标，启动器按自己的形状裁剪、按需移动它，而不是把 `png` 缩小放在启动器自己的底板上。每个图层是 108 dp 的方形，PNG 缩放到 432 像素；启动器显示中央 72 dp（288 像素），并用一个可能裁到中央 66 dp（264 像素）以外任何部分的形状遮罩它，所以标志要放在这个圆内，背景铺满整个方形。`background` 是一张 PNG，或 `"#1F1F1F"` 这样的颜色。`monochrome` 是一个只看透明度的形状，用户打开主题图标时，Android 13 及以后的版本给它着色；没有它时，图标在那里保持原色。安装包仍保留 `icon.android.png`（没有时用 `icon.png`）作为普通位图图标，但 Android 9（NSGo 支持的最低版本）及以后的启动器都会选用自适应图标；没有 `png` 时，工具用前景叠在背景上画出它。不配置自适应层时，启动器显示 Android 位图，没有时用共享的 `png`。

`android.uses_cleartext_traffic: true` 让独立 APK 或 App Bundle 通过清单标志和网络安全策略允许任意主机的明文 HTTP；两项设置同时为 true 时，它优先。仅允许回环地址时用 `android.loopback_cleartext: true` 允许 APK 或 App Bundle 通过明文 HTTP 访问 `localhost`、`127.0.0.1` 和 `::1`，例如播放应用自己的本地服务器提供的视频。该网络安全策略禁止访问其他主机时使用明文。嵌入 AAR 时，在宿主应用中配置 Android 网络安全策略。

每个构建在启动时还接受 NSGo 自己的参数，例如 `--nsgo-fps`（[运行与调试](debugging.md#所有构建都接受的参数)）。在 `nsgo dev` 中，Command/Control+R 可从所有打开的窗口重新加载；当应用函数仍有其他窗口运行时，主视图关闭后也仍然可用。

## Android 原生类

在应用的 `nsgo.yaml` 中列出预编译的 Android 类，即可通过 `core.Native` 使用自定义 View。

```yaml
android:
  classes: [java/BadgeView.jar, java/Helpers.dex]
```

相对路径以 `nsgo.yaml` 所在目录为基准。每个路径指向一个 `.dex` 文件，或一个包含 D8 输出的 JAR，其中 `classes.dex`、`classes2.dex` 等文件位于归档根目录。准备这些文件时，给 D8 传入 `--min-api 28`。有了预编译文件，NSGo 在 arm64 目标上只用 Go 就能构建 APK 或 Android App Bundle。Android 开发会话会在所列文件发生变化时重新构建。嵌入式 AAR 所用的 Java 依赖由宿主的 Android 构建提供。[D8 文档](https://developer.android.com/tools/d8)

[Android 原生示例](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) 注册了一个带公开 `Context` 构造函数的类，并通过 Go 属性配置它。

## 游戏

在 `nsgo.yaml` 中设置 `game: true` 将应用声明为游戏。Android 将应用归为游戏并使用系统的游戏模式优化。macOS 和 iOS 启用游戏模式支持，macOS 的默认分类为游戏，Linux 在桌面入口中加入 `Game` 分类。显式设置的 `macos.category` 或 `apple.info` 中的游戏模式键优先。

应用支持物理手柄时，设置 `gamepad: true`。Android 将手柄和触摸屏声明为可选。macOS、iOS 和 tvOS 声明 Extended Gamepad 配置，tvOS 还声明 Siri Remote 的 Micro Gamepad 配置，`apple.info` 中的手柄键优先。

## 许可证声明

`nsgo build` 将 `THIRD_PARTY_NOTICES.txt` 放入独立应用包的资源中，包含目标使用的 Go 模块、Go 运行时和 NSGo 随包提供的 Java 或 JavaScript 运行时的许可证文本。Web 构建按文件内容为其命名，与其他资源一致。应用可通过 `core.ThirdPartyNotices()` 在致谢页面显示相同的文本。开发构建、测试和嵌入库构建中此函数返回空字符串。

默认情况下，缺少第三方许可证或无法识别其许可证会使构建失败，检测到著佐权（copyleft）许可证时会发出警告。应用所在的 Go 工作区（`go.work`）中列出的模块与应用自身模块一样视为第一方代码：其中包含的许可证文件会被打包，不会触发第三方检查。两条规则均可设为 `error` 或 `warn`。`allow` 按完整的模块路径免除两条规则，构建找到的许可证文本仍会打包。

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## 添加库

用 `nsgo add` 添加库，也就是一个 Go 模块。它是先展示计划的 `go get`：

```sh
nsgo add -list                           # 列出 NSGo 内置索引中的库和组件
nsgo add -list icons flags               # 不区分大小写地按词在名称、简介和标签中筛选
nsgo add media                           # 从 NSGo 内置索引解析短名称
nsgo add github.com/acme/chart           # 最新的正式版本，go.mod 已有它时保持不变
nsgo add github.com/acme/chart@v1.3.0    # 这个版本，即使低于 go.mod 中的版本
nsgo add -dry-run github.com/acme/chart  # 只打印计划，什么也不写
```

短名称（首段不含 `.`）只从 NSGo 的内置索引（嵌入 `nsgo` 的 `cmd/nsgo/registry.yaml`，不请求网络也不缓存）解析。短名称按与模块路径相同的方式规划：条目指定了 `version` 时用该版本，否则用 `@upgrade`，并拒绝解析到未打标签提交的模块（提示改用带版本的模块路径）。未知名称会提示运行 `nsgo add -list`。`nsgo add -list [words...]` 打印每个匹配条目的名称、类型（`library` 或 `component`）、模块路径和简介，在模块内外均可运行。类型为 `component` 的条目会在列表中显示，但在组件复制支持落地前 `nsgo add` 会拒绝添加它们。

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

对每个模块，计划列出它的版本和发布日期，以及它的所有者：主机，在 github.com 这类代码托管站点上还有账号；`go.mod` 里还没有来自这个所有者的模块时会注明。适用时，接着列出撤回和弃用通知、没有发布标签的版本、对该模块的 `replace`、引入的每个模块和原生库经分类器识别出的许可证（若注册表声明的许可证与识别结果不一致也会注明）、每个目标的原生库及其许可证和下载主机、在某目标上无法构建的包（例如构建约束排除了全部文件），以及其根包的 import 行。目标检查覆盖应用展开后的 `build.targets`，没有 `nsgo.yaml` 时检查本机目标。若模块带有 [`nsgo-module.yaml`](authoring/shipping.md#模块清单)，计划会改用它声明的 `import` 包、列出应用 `build.targets` 中其 `targets` 缺少的目标、连同 `nsgo add <module>#<name>` 命令列出它的 `components`，并在计划最后按行标记打印作者的 `notes`。然后是 `go.mod` 中改变的行（包括 `go` 和 `toolchain` 行）、此后会运行另一个版本的 `go tool` 命令、从模块自己的主机获取的模块，以及 `go.sum` 收下却未经校验和数据库检查的模块。`go get` 会把还没有包导入的模块标为 `// indirect`，有包导入它之后，`go mod tidy` 会去掉这个标记。

在终端中，`add` 写入前会先询问，`-y` 则不经询问直接应用计划；不在终端中又没有 `-y` 时，它什么也不写，并以状态 1 退出。以 Ctrl+C 等方式中断时，`go.mod` 和 `go.sum` 保持原样，并以状态 130 退出。`go.mod` 已经依赖的模块保持原样，只打印其版本，除非输入了版本。

规划只运行 go 命令，作用于 `go.mod` 和 `go.sum` 的副本：

- 使用模块已在用的工具链并设置 `GOTOOLCHAIN=local`，因此不会下载或运行其他工具链；
- 只经由 `GOPROXY` 中第一个 `direct` 之前列出的模块代理获取，`direct` 改为 `off`，因此只有 `GOPRIVATE` 或 `GONOPROXY` 标记的模块从它们自己的主机获取，`GONOSUMDB` 和 `GOAUTH` 保持不变；
- `go get` 设置 `GOWORK=off`，因此在工作区中，它只为这个模块本身规划 `go.mod`，与 `GOWORK=off go get` 写出的一致，并在计划中注明；按目标列出依赖包时通过 `-overlay` 和 `-mod=readonly` 读取规划中的 `go.mod` 与 `go.sum`，因此同样可在工作区中运行并忽略 `vendor` 目录。

无论是否给出 `-y`，`add` 都会拒绝：

- 把 NSGo 的依赖移到伪版本或预发布版本，依赖 NSGo 某个提交的库就会这样做；要有意这样做，先运行 `go get github.com/nsgo-dev/nsgo@<版本>`；
- 需要比模块的工具链更新的 Go 的模块；先用 `go get go@<版本>` 提高模块的 Go 版本；
- 经由 `@latest` 这样的查询降低模块的版本；输入具体版本才会降低，计划称之为降级；
- 模块或原生库的许可证不满足应用的 `licenses` 策略（默认拒绝未识别或缺失的许可证文本，`licenses.copyleft: error` 下拒绝著佐权许可证），并给出应在 `nsgo.yaml` 中添加的 `licenses.allow` 条目或 `warn` 设置；`add` 不会修改策略。

只有在规划之后 `go.mod` 和 `go.sum` 都没有改变时，它才写入这两个文件，各自先写入临时文件再改名覆盖；出错或被中断时，两个文件都恢复原样。有 `vendor` 目录的模块，计划会把 `go mod vendor` 列为下一步。

`add` 是 NSGo 0.3.4 之后新增的。在固定为 0.3.4 或更早正式版本的模块中，已安装的 `nsgo` 不会为它运行[模块的 nsgo](#模块的-nsgo)，而是打印引入 `add` 的 `go get github.com/nsgo-dev/nsgo@<版本>`；在那里，`go tool nsgo add` 运行的是固定的 nsgo，它不认识 `add`。

### 自定义注册表

团队可以在 `nsgo.yaml` 的 `registries:` 下为自己的库和分支命名，同时不会覆盖 NSGo 自己的短名：

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

每个键都是 `@` 加上 1 到 64 个小写字母、数字或连字符（不能以 `-` 开头或结尾，`@nsgo` 为保留名）。每个值都是不带用户凭据、查询参数和片段的 `https` URL（仅回环主机允许 `http`），或相对于 `nsgo.yaml` 的路径。未知字段和非法条目都会带行号报错，`nsgo` 也绝不会自行把未配置的注册表写入 `nsgo.yaml`。

```sh
nsgo add @acme/chart                 # 通过 @acme 解析 chart；不带前缀的短名不会查找自定义注册表
nsgo add @acme/chart@v1.3.0          # 指定版本
nsgo add -list                       # 列出 NSGo 内置索引及所有已配置注册表的条目（自定义条目带 @前缀）
nsgo add -list @acme charts          # 按注册表前缀和关键词（名称、描述、标签）筛选
```

注册表文件是单个不超过 4 MiB 的严格 YAML 文档，包含 `version: 1` 和 `items` 列表（`name`、`module`、可选 `component`、可选标签 `version`、单行 `description`、SPDX `license`、可选 `https` `homepage` 以及可选小写 `tags`），禁止锚点、别名、合并键、控制字符和 Unicode 格式字符。远程注册表最多跟随 10 次重定向（拒绝重定向到明文 HTTP 或非回环 HTTP），连接超时 30 秒、总超时 5 分钟，并带 ETag 原子缓存到 `<用户缓存目录>/nsgo/registries/<sha256>.yaml`。离线时 `nsgo add` 会复用缓存副本，并在计划第一行与注册表和 URL 一起显示缓存时长；没有缓存副本时，错误信息会指明 URL。私有注册表可使用仓库内的文件或内网服务器，私有 Go 模块继续沿用 `GOPRIVATE` 和 `GOAUTH`。

`nsgo add` 也可以复制模块在 `nsgo-module.yaml` 中声明的组件（`nsgo add [-diff] [-dir D] [-tests=false] name|@registry/name|module[@version]#component`），重写其导入路径、生成多语言目录、检查许可证并在 `nsgo-copy.yaml` 中记录来源。详见[复制组件](copying-components.md)。

## 移除库

当模块中不再有任何包导入某个库时，用 `nsgo remove` 移除它。它接受 NSGo 内置索引中的短名、`nsgo.yaml` 的 `registries` 中的 `@注册表/名称` 或 Go 模块路径，写入前会在 `go.mod` 和 `go.sum` 的副本上预览 `go mod tidy`：

```sh
nsgo remove media                           # 从 NSGo 内置索引解析短名
nsgo remove @acme/chart                     # 通过已配置的自定义注册表解析名称
nsgo remove github.com/acme/chart           # 展示 go mod tidy 将移除的内容，询问后再写入
nsgo remove -dry-run github.com/acme/chart  # 只打印计划，什么也不写
nsgo remove -y github.com/acme/chart        # 不经询问直接应用计划
```

```text
github.com/acme/chart
  module     remove github.com/acme/chart v1.3.0

example.com/hello
  go.mod     - require github.com/acme/chart v1.3.0
             - require example.com/units v1.0.0
             - require example.com/stray v0.1.0, also tidied
  go.sum     - 6 lines
Apply these changes? [y/N]
```

在运行 `go mod tidy` 之前，`remove` 用 `go mod why -m`（覆盖所有构建标签，包括 `_ios.go` 和测试文件）检查导入；只要模块中还有包直接导入该库，就拒绝并指出该包。解析为已复制组件的名字也会在规划前被拒绝。使用自定义注册表时，计划第一行会与 `add` 一样显示 `registry @<名称> (<来源>)`。

`remove` 在与 `add` 相同的环境（`GOTOOLCHAIN=local`、`GOWORK=off` 和仅经由代理的 `GOPROXY`）中运行 `go mod tidy`，绝不降低其他模块的版本；添加该库时被提高的版本会保留，最终结果与 `go mod tidy` 写出的一致。计划中会标明：

- 与所移除库及其连带移除的依赖无关的行标为 `also tidied`；
- 因其他依赖仍需要或 `go.mod` 声明了其 `tool` 而保留的库会说明原因；
- `go.mod` 中针对该库的 `replace` 会注明原样保留。

确认提示、`-dry-run`、`-y`、无终端运行、中断恢复、原子写入以及 `go mod vendor` 提示均与 `add` 相同。`remove` 同样是 NSGo 0.3.4 之后新增的。
## 来自 Go 包的库

桌面应用构建和目标测试对应用代码使用 `CGO_ENABLED=0`，NSGo 自身也遵循这一规则。应用包若含有 cgo 文件，构建会列出这些文件并停止，不会静默丢弃它们。原生库请使用 purego 和 `nsgo-natives.yaml`。

导入 `base/terminal` 的应用也会附带 libghostty-vt：Windows 和 Linux 包将库放在可执行文件旁，macOS 和 iOS 则将其签入应用的框架目录。[嵌入](embedding.md)介绍了 iOS 宿主使用的配套 XCFramework。

依赖可以在 `nsgo-natives.yaml` 中声明预编译的桌面共享库，从该文件的版本 2 起还可以声明 iOS 和 tvOS 的框架。NSGo 会校验其 SHA-256，在签名前将其复制进应用，并将其纳入安装程序；应用作者无需执行额外步骤。从版本 2 起，依赖还可以声明 Linux 软件包，`.deb` 和 Arch 软件包会在应用自身的 `linux.depends` 和 `linux.recommends` 之后依赖或推荐它们。[原生库](native-libraries.md)介绍了包作者使用的格式和加载路径。

## 扩展命令

`nsgo` 自身不认识的命令会交给扩展执行，与 git 和 cargo 的做法相同，这样基于 NSGo 的库可以把自己的命令加到 `nsgo` 上：

1. 在模块中，从工作目录向上找到的 `go.mod` 声明了命令名为 `X` 的工具时，`nsgo X args…` 运行 `go tool X args…`。命令名是工具包路径的最后一段，`/v2` 这样的主版本后缀之前的那一段。扩展的版本因此就是模块所依赖的版本。
2. 否则运行 `PATH` 上名为 `nsgo-X` 的程序，在模块之外同样可用，例如项目还不存在的时候。
3. 否则 `nsgo` 打印用法并以状态 2 退出，与任何未知命令相同。

内置命令总是优先，名字不是由字母、数字、`-` 和 `_` 组成的命令什么也不运行。扩展得到原样的参数、`nsgo` 的标准输入、输出和错误，以及加上 `NSGO_EXTENSION=1` 和 `NSGO_VERSION`（`nsgo` 模块的版本，从源码检出构建时为空）的环境变量；`nsgo` 以扩展的退出状态退出。`nsgo help` 打印的用法会列出找到的扩展及各自的来源。

库以一个 Go main 包提供扩展，包所在目录名就是命令名，例如 `nsgo maps` 对应 `example.com/maps/cmd/maps`。应用用 `go get -tool example.com/maps/cmd/maps@latest` 把它加入自己的模块；`go install example.com/maps/cmd/nsgo-maps@latest` 则在 `PATH` 上放一个 `nsgo-maps` 供模块之外使用，它可以运行与工具相同的代码。

### 模块的 nsgo

安装在 `PATH` 上的 `nsgo` 不会用与项目所固定版本不同的版本构建项目。在 `go.mod` 以另一个版本声明工具 `github.com/nsgo-dev/nsgo/cmd/nsgo` 的模块中，`nsgo` 先以相同参数运行模块的 `nsgo`，即 `go tool nsgo`，由它解析内置命令和扩展，并以它的退出状态退出。它的环境中的 `NSGO_DELEGATED=1` 防止它再这样做一次，`NSGO_NO_DELEGATE=1` 则改为运行被调用的那个 `nsgo`。在模块之外、在没有这个工具的模块中、在 NSGo 自己的模块中以及版本相同时，一切照旧。比固定版本更新的内置命令不会交出去，例如在固定 0.3.4 的模块中运行 `add`：`nsgo` 以状态 1 退出，并给出引入它的 `go get`（[添加库](#添加库)）。`nsgo version` 会说明运行的是哪一个，例如 `nsgo v0.4.0 (the module's; called as v0.3.1)`。

## 安装程序

对桌面目标，`build` 会把供用户安装的文件写到 `dist/releases`，每个文件旁附带 `.sha256` 校验和：

| 目标 | 安装程序 |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`，打开后显示应用、一个箭头和“应用程序”文件夹的链接，提示把应用拖过去，用 `sign.identity` 签名并[公证](#公证) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`，原生 Windows 安装程序，为当前用户安装，再次安装时装回用户之前选的目录，应用运行中会先关闭它，带开始菜单快捷方式、可选的桌面快捷方式，以及只删除自己装过的文件的卸载程序（应用为 Windows 包签名时，安装包与卸载器都[已签名](#为-windows-包签名)）；`windows.command_line` 还会安装 `.com` 伴侣，并把应用目录加入用户的 `Path`，安装后新开的控制台可直接运行应用的命令；Win+R 同样会找到伴侣，它会启动应用并关掉为它打开的控制台；只有当该目录是安装程序添加的时，卸载程序才会把它从 `Path` 中移除，用户原有的条目不受影响 |
| Linux | 供 Debian 和 Ubuntu 使用的 `<name>-<version>-linux-<arch>.deb`，以及供 Arch Linux 使用的 `<name>-<version>-linux-<arch>.pkg.tar.gz`，把应用装到 `/opt/<name>`，并带命令、桌面入口和图标；还有 `<name>-<version>-linux-<arch>.AppImage`，无需安装即可在任何发行版上运行 |

Arch 包包含 `.MTREE`，供 `pacman -Qkk` 检查已安装文件的内容与元数据。

`-installers=false` 或 `build.installers: false` 会省略所有桌面安装程序和商店包，但仍构建应用本身。若只跳过部分桌面系统，在 `build.skip_installers` 中列出 `macos`、`windows` 或 `linux`。`-skip-installers` 用逗号分隔的系统名替换此列表；`-skip-installers=` 清空列表。

构建 DMG 时，工具通过 `hdiutil attach` 挂载磁盘映像；没有登录图形会话时，系统可能拒绝挂载。在无图形会话的 Mac 上，传入 `-skip-installers=macos` 或设置 `build.skip_installers: [macos]`，即可保留已签名的 `.app`，同时继续构建 Windows 和 Linux 的安装程序。

Windows 安装与卸载程序只需 Go 即可在任何系统上构建，界面使用 Windows 原生对话框。程序按系统界面语言，从应用文案中它有译文的语言里选择，包括简体和繁体中文；`/LANG=<LCID>` 为单次运行指定语言，例如 `/LANG=2052` 使用简体中文。`/S` 静默安装或卸载；放在最后的 `/D=<目录>` 指定安装目录，可含空格；`/RELAUNCH` 在更新后启动应用。不传 `/D` 时，升级装在被替换的那次安装所在的目录。

安装程序可以使用应用自己的图片和图标，未指定时使用应用图标或内置图片：

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # 磁盘映像窗口的背景，窗口按它的点尺寸设定大小
  dmg_icon: assets/DMGIcon.png              # 磁盘映像的图标：.icns 或正方形 PNG
windows:
  installer_icon: assets/Setup.png          # 安装程序的图标：.ico 或正方形 PNG
  uninstaller_icon: assets/Uninstall.png    # 卸载程序的图标
```

背景 PNG 旁放一张两倍尺寸的同名图（例如 `DMGBackground@2x.png`），在 Retina 屏幕上就能保持清晰。应用图标位于距左边四分之一处，“应用程序”位于距右边四分之一处，图标连同下方的名称整体上下居中，内置图片的箭头就画在它们之间；自定义背景时请为它们留出位置。Linux 软件包没有专门的图片，安装的是应用图标。AppImage 需要 FUSE（大多数发行版自带），与软件包一样使用系统的 GTK 4；它的运行时首次构建时下载到用户缓存中。

AppImage 根据 `release.github` 或 GitHub 远程 `origin` 嵌入 `gh-releases-zsync` 定位信息，选择最新稳定 Release 中对应应用和架构的文件。发布时把生成的 `.AppImage.zsync` 与 `.AppImage` 一起上传。使用其他服务器时，把 `linux.appimage_update` 设为 `zsync|https://example.com/latest.AppImage.zsync`，该稳定 URL 的服务器须支持 HTTP 范围请求；也可设为 `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync`，选择预发布频道。显式空字符串会禁用内嵌发现；既没有 GitHub 仓库也未配置定位信息时同样留空。无论是否内嵌定位信息，都会生成 `.zsync` 文件，与签名 appcast 分开。

## 商店包

`-channel store` 或 `updates.channel: store` 为各商店构建桌面和 Android 目标，由商店负责更新，不再生成安装程序和安装脚本：

| 目标 | 商店包 |
| --- | --- |
| macOS | 用于 Mac App Store 的 `<name>-<version>-macos-<arch>.pkg`：应用运行在 App Sandbox 中，用描述文件对应的身份签名，再用团队的安装器身份打包 |
| Windows | 用于 Microsoft Store 的 `<name>-<version>-windows-<arch>.msix`，发布时由商店签名 |
| Linux | 可直接安装的 `<name>-<version>-linux-<arch>.flatpak`，另带含 AppStream 元数据的 `.tar.gz` 和 `flatpak/<id>.yml`，供 Flathub 或 flatpak-builder 在 GNOME 运行时上构建 |
| Android | 用于 Google Play 的 App Bundle `<name>-<version>-android-<arch>.aab`，用上传密钥 `sign.keystore` 签名 |

MSIX 从各语言目录的 `appName` 读取显示名称，缺少匹配时回退到源语言；开始菜单、任务栏和商店图标包含 100%、125%、150%、200% 和 400% 版本。工具直接在 macOS 上生成资源索引，无需 Windows SDK。

在商店渠道，`-target macos` 选择两种 macOS 架构，和 `-target macos_universal` 一样，生成一份 `<name>-<version>-macos-universal.pkg`。使用 `-target android_arm64,android_x64` 生成一份包含 `arm64-v8a` 和 `x86_64` 的 `<name>-<version>-android-universal.aab`。构建 x86_64 需要 Android NDK。

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType，Mac App Store 要求填写
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # 网络、用户选择的文件和 apple.info 说明的权限之外的授权
windows:
  store:                               # 按 Partner Center 的“产品标识”填写
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # 应用使用的设备，由 Windows 向用户询问
linux:
  summary: Says hello                  # 软件中心显示的一句话简介
  license: MIT                         # SPDX 表达式；默认为 LicenseRef-proprietary
  # flatpak_runtime: "51"              # GNOME 运行时的版本
android:
  target_sdk: 36                       # Google Play 要求的 targetSdkVersion
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # Mac App Store 的描述文件
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # 默认取钥匙串中描述文件所属团队的安装器身份
```

未设置 `android.target_sdk` 时，运行时以 API 36 为目标。[Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) 自 2026 年 8 月 31 日起要求新移动应用和更新以 API 36 为最低目标。低于 API 36 时，Android App Bundle 构建失败，独立 APK 构建发出警告后继续。

没有小组件且未设置 `sign.macos_profile` 时，Mac 包不签名：它能在你的 Mac 上以沙盒方式运行，可用来测试沙盒，但无法上传。沙盒中的应用只能访问自己的容器、网络和用户选择的文件。带小组件的 store 构建需要 `<id>` 的 `sign.macos_profile`，以及 `<id>.widgets` 的 macOS `sign.widgets_profile`；两者必须属于同一团队，并授予 `apple.app_group`（默认 `group.<id>`）。应用与扩展都使用这个共享容器，不添加主目录例外。`-installers=false` 保留沙盒和 profile 签名，仅省略 `.pkg` 及安装器身份。用 Transporter 上传 `.pkg`，在 Partner Center 上传 `.msix`，在 Play Console 上传 `.aab`；Release 中有了清单引用的归档后，把 `flatpak/<id>.yml` 提交到 Flathub，也可以用 `flatpak-builder` 在本地构建。用 `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak` 安装 bundle；需已安装匹配的 GNOME 运行时，或在配置的远程仓库中可取得它。构建以 Go 写出 bundle，无需 Linux 工具链。商店包在未提供图标时使用透明图标，未设置 `linux.categories` 时归入 Utility。商店之外安装 MSIX 时，用 [`sign.certificate`](#为-windows-包签名) 签名；证书主题必须与 `windows.store.publisher` 一致，接收设备也必须信任证书。不配置签名时，由商店为上传的包签名。

在 macOS 和 iOS 上，滚动视图的边缘效果（`Scroll.EdgeEffects`）、macOS 上没有指定 `IOS.BackdropMaterial` 的背景模糊 `Blur`，以及背景颜色滤镜（单独使用，或与没有指定 `IOS.BackdropMaterial` 的模糊组合使用）像 AppKit 和 UIKit 自己的材质与边缘效果一样，通过 Core Animation 的私有 `CABackdropLayer` 和 `CAFilter` 绘制，因为没有公开 API 能按半径模糊、让模糊程度在视图上渐变或对背景应用颜色矩阵。App Store 审核可能拒绝使用私有 API 的应用：NSGo 只在带边缘栏的滚动视图和这些背景滤镜中调用它们，但每个 macOS 和 iOS 构建都包含它们的名称。

`build` 写出的每个 Apple 包，即应用、它的小组件扩展、App Clip 和 Apple Watch 应用，以及 `-dynamic` 的 `-embed` 框架，都带有隐私清单 `PrivacyInfo.xcprivacy`，声明 NSGo 和 Go 运行时用到的需要理由的 API：用户默认设置（`CA92.1`）、文件时间戳（`C617.1`）和系统启动时间（`35F9.1`）。`apple.privacy` 添加应用自己的声明：`accessed_apis` 给出每个类别的理由，另有 `tracking`、`tracking_domains` 和 `collected_data`，后者的条目按 Apple 的命名写成 `NSPrivacyCollectedDataTypes` 的条目；`resources/` 中的 `PrivacyInfo.xcprivacy` 会与这些声明合并，而不是被替换。

iOS、tvOS 和 watchOS 的设备构建会在应用及其扩展中写入 App Store Connect 检查的 SDK 与 Xcode 元数据，并加入 `UIRequiredDeviceCapabilities: [arm64]`。模拟器构建不会写入这些仅设备条目；`apple.info` 中显式设置的值优先。`apple.multiple_scenes: true` 会在 iOS 应用的场景清单中将 `UIApplicationSupportsMultipleScenes` 设为 true，默认值为 false：此后用户可以在 iPad 上打开 App 的多个窗口，每个窗口都重新显示 App 的主视图，拥有各自的状态，同时共享 App 的信号和存储，直到用户关闭该窗口。

### 发布到 Google Play

启用 Google Play Developer API，并在 Play Console › 用户和权限 中授予服务账号（或用户账号）发布此应用的权限。[Google Play API 设置](https://developers.google.com/android-publisher/getting_started)

`nsgo publish` 按以下顺序向 Google Play 进行身份验证：

1. **`NSGO_PLAY_SERVICE_ACCOUNT`**（设置时优先）：服务账号的 JSON 密钥内容或密钥文件路径。
2. **Application Default Credentials (ADC)**（未设置 `NSGO_PLAY_SERVICE_ACCOUNT` 时自动回退，使用 `https://www.googleapis.com/auth/androidpublisher` 作用域）：
   - **本地开发（无需密钥文件）**：运行 `gcloud auth application-default login --impersonate-service-account=<服务账号>` 模拟发布服务账号（需在 Google Cloud 中向你的账号授予该服务账号的 `roles/iam.serviceAccountTokenCreator` 角色；gcloud 默认 OAuth 客户端不能直接请求 `androidpublisher` 作用域，因此推荐使用服务账号模拟）。
   - **GitHub Actions 与 CI（无需密钥文件）**：通过 `google-github-actions/auth` 配置工作负载身份联合（Workload Identity Federation），它会自动生成 `external_account` 配置并设置 `GOOGLE_APPLICATION_CREDENTIALS`。
   - **其他 Google Cloud 环境**：`GOOGLE_APPLICATION_CREDENTIALS`、gcloud ADC 文件，或 GCE/Cloud Run 元数据服务器。

命令会输出所用凭据的类型和账号邮箱（绝不包含任何密钥）；当 Google Play 返回 HTTP 401 或 403 时，错误信息会指明被拒绝的身份，并提示在 Play Console › 用户和权限 中为其授予应用权限。

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

命令在 `build.output/releases` 中查找当前项目版本的 App Bundle。有多个构建时，在参数后传入 `.aab` 路径以选定文件。轨道填写 `internal`、`production` 或封闭测试的轨道 ID。命令从包中读取包名和版本代码，确认版本代码高于该轨道上的所有版本后，再上传包并提交发布。

不传 `-rollout` 时，新版本会面向该轨道的所有用户发布；生产轨道会明确提示这是 100% 全量发布。要先向 10% 的用户发布，并让其余用户继续使用上一已完成发布的版本：

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

发布名称和 Play 应用内更新优先级（0 至 5 的整数）均可省略。如果项目有[商店列表](#商店列表)，命令会在同一次编辑中将各语言的 Play 更新说明附到新上传的版本。直接传入 `.aab` 文件时，用 `-listings DIR` 指定更新说明的来源。命令不会上传其他商店列表元数据。

在项目目录中管理分阶段发布，无需再次上传 App Bundle：

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

发布比例必须大于 0 且小于 1。`increase` 只能提高当前比例，不能降低。`halt` 停止向新用户分发，`resume` 按此前的比例恢复分发，`complete` 将正在进行的发布扩展到 100%。已暂停的发布须先恢复，再提高比例或完成。这些操作要求轨道上恰好有一个分阶段发布。此前的更新被拒绝后，如果 Play 要求暂缓送审，请传入 `-changes-not-sent-for-review`，再到 Play Console › 发布概览中将已提交的更改送审。

## 商店列表

商店元数据（标题、副标题、简介、完整描述、关键词、更新说明、链接、截图和预览视频）以纯文本 YAML 和 Markdown 存放在仓库的 `store/` 目录中（可在 `nsgo.yaml` 中用 `store.dir` 修改）：

```text
store/
  listing.yaml              # version: 1、default_locale、app_store 与 google_play 设置
  en-US/
    listing.yaml            # version: 1、title、subtitle、short_description、keywords、URL 与媒体路径
    description.md          # 完整描述（可选文件，代替 YAML 中的 description）
    release_notes.md        # 更新说明（可选文件，代替 YAML 中的 release_notes）
    promotional_text.md     # App Store 宣传文本（可选文件）
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

顶层和各语言的 `listing.yaml` 都必须包含 `version: 1` 并拒绝未知字段。规范的语言目录名（例如 `zh-Hans`）会自动映射到各商店的语言代码（App Store Connect 使用 `zh-Hans`，Google Play 使用 `zh-CN`），也可用 `app_store.locale` 或 `google_play.locale` 单独覆盖。

```sh
nsgo publish -store all -dry-run                  # 仅校验字数限制、语言与媒体文件，不上传
nsgo publish -store appstore,play                 # 校验并上传至 App Store Connect 与 Google Play
nsgo publish -store play -track production -version-code 10400
```

仅上传商店列表时，`-track`（或 `google_play.track`）还会更新该轨道的 Play 更新说明。如果轨道上有多个发布，必须用 `-version-code` 唯一指定目标。不指定版本代码时，轨道上只有一个发布就更新该发布；空轨道只会生成一份带更新说明的草稿，不会直接发布。用 `-changes-not-sent-for-review` 提交 Play 列表编辑而不送审。

校验会在读取凭据或发起任何 HTTP 请求之前完成，检查必填项、语言代码、URL 协议、媒体文件及数量（App Store 每种显示类型最多 10 张截图、3 段预览；Google Play 每种图片类型最多 8 张截图）以及字符上限（App Store：标题 30、副标题 30、关键词 100、宣传文本 170、描述 4000、更新说明 4000；Google Play：标题 30、简短描述 80、完整描述 4000、更新说明 500）。

上传凭据来自环境变量或 Google Application Default Credentials：App Store Connect 读取 `NSGO_APP_STORE_KEY`、`NSGO_APP_STORE_KEY_ID` 和 `NSGO_APP_STORE_ISSUER`（未设置时回退到公证密钥 `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID` 和 `NSGO_NOTARY_ISSUER`）；Google Play 优先读取 `NSGO_PLAY_SERVICE_ACCOUNT`（服务账号 JSON 文件路径或 JSON 文本），未设置时回退到 Application Default Credentials（`gcloud auth application-default login --impersonate-service-account=…`、`GOOGLE_APPLICATION_CREDENTIALS`、工作负载身份联合或 GCE 元数据）。

### 商店合规

可以在 `nsgo.yaml` 中记录各项发布问卷的进度。

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

完成问卷后将对应条目标记为 `true`。匹配的 `-channel store` 或 `-channel steam` 构建会提醒你处理仍为 `false` 的条目。无需在 YAML 中跟踪的条目可以省略。

- 在 App Store Connect 填写[年龄分级问卷](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating)和[应用隐私信息](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy)。
- 根据 Apple 的[加密出口合规问卷](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation)，将应用的回答以 YAML 布尔值写入 `apple.info.ITSAppUsesNonExemptEncryption`。如果 Apple 提供批准代码，将其以字符串写入 `apple.info.ITSEncryptionExportComplianceCode`。也可以在上传时回答问卷并省略这些键。Apple 商店构建会检查这些键的类型和包内隐私清单的结构。
- 在 Play Console 填写[数据安全表单](https://support.google.com/googleplay/android-developer/answer/10787469)。仅通过内部测试轨道分发的应用可免填。
- 在提交游戏审核前，在 Steamworks 填写[内容调查](https://partner.steamgames.com/doc/gettingstarted/contentsurvey)。
## Steam depot

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

可设定 `updates.channel: steam` 作为默认渠道。请选择 macOS、Windows 和 Linux 目标。将各个 `dist/<name>-<version>-<target>` 目录分别上传到对应的 Steam depot，并将 macOS 的应用包、Windows 和 Linux arm64 的可执行文件或 Linux x64 的 `steam-launch.sh` 设为启动选项。Steam 负责更新。产物不包含安装器、自更新程序或 `steam_appid.txt`。

Linux x64 depot 内含 Steam Linux Runtime 3.0 和 4.0 所需的 GTK 4 及其依赖，启动脚本仅在系统没有 GTK 4.14 或更新版本时使用它们。请把 `nsgo-gtk/` 与启动脚本放在同一目录：其中的 `licenses/` 收录这些库的许可证、构建所用的源码和构建脚本，这是 LGPL 对 GLib、Pango 和 GTK 的要求。Linux arm64 需要运行环境提供 GTK 4。

要在 Steam 客户端之外本地测试，在 `nsgo.yaml` 中设定 `steam: {app_id: 480}`，将 480 换成你的 Steamworks App ID。`nsgo dev` 会将 ID 写入原生构建目录内的 `steam_appid.txt`，并从该目录启动应用。[Steamworks API](https://partner.steamgames.com/doc/api/steam_api)、[SteamPipe](https://partner.steamgames.com/doc/sdk/uploading)。

## 发布到 GitHub

构建包含 macOS、Windows 或 Linux 目标时，`dist/releases` 还会包含 `install.sh` 和 `install.ps1`，它们从 `release.github` 指定的 GitHub 仓库的 Releases 安装应用；未指定时取应用 Git 远程 `origin` 所在的仓库，两者都没有时 `build` 不写脚本并给出提示。把其中顶层的文件（不含 `miniprogram/`）上传到标签为 `v<version>` 的 Release（`release.tag_prefix` 可替换 `v`，脚本会编码前缀中的 URL 保留字符）：

```sh
gh release create v1.2.0 dist/releases/*.*
```

之后用户用一行命令即可安装或更新应用，构建时会打印出来：

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS 和 Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

在 macOS 上，脚本把应用从磁盘映像复制到 `/Applications`，无写权限时复制到 `~/Applications`；在 Linux 上通过 `sudo` 用 `pacman` 安装 Arch 软件包，否则用 `apt-get` 或 `dpkg` 安装 Debian 软件包；在 Windows 上静默运行安装程序，装到应用已安装的目录。安装前都会先核对校验和。`<NAME>_VERSION`（应用名的大写形式，例如 `HELLO_VERSION=1.1.0`）安装其他版本，`<NAME>_DOWNLOAD_URL` 从镜像下载。

## 发布到 itch.io

在 `nsgo.yaml` 中将 `itch.project` 设为 itch.io 游戏的 `owner/game` 标识。可以按构建目标在 `itch.channels` 中覆盖频道名称。默认频道为 Web 的 `html5`、macOS 的 `osx-<arch>`、Windows 的 `windows-<arch>` 和 Linux 的 `linux-<arch>`。

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

在 CI 中将 `BUTLER_API_KEY` 设为机密变量，然后构建并上传。

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

如果覆盖 `-output` 或 `-version`，两条命令需使用相同的值。工具上传各目标的包目录，并将 itch.io 的版本设为构建版本。NSGo 使用 `PATH` 上的 `butler`，也可从 itch.io 下载固定版本。首次上传 Web 构建后，将 itch.io 游戏类型设为 HTML，并将上传的版本设为可在浏览器中运行。[Butler 文档](https://itch.io/docs/butler/pushing.html)

## 自动更新

`updates` 让应用按所在平台和用户获取它的渠道保持最新：

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # nsgo keygen 打印的公钥
  # channel: store                    # direct、store、steam 或 none；有 key 时默认 direct，没有时为 none
  # feed: https://example.com/hello/  # appcast 和安装程序所在的地址；默认为 GitHub 上最新的 Release
  # automatic: false                  # 只在要求时检查；默认为 true
  # automatic_downloads: true          # 仅 macOS 的 Sparkle 自动下载；默认为 false
```

`nsgo keygen` 打印一对密钥，不写任何文件：把公钥填进 `updates.key` 并提交；私钥不要放进仓库，存进密码管理器，并在构建发布的地方设为 `NSGO_UPDATES_KEY`，例如 GitHub Actions 的 secret。每次 direct 构建都用私钥签名安装程序，并在旁边写出 `appcast-<目标>.xml`：一个 [Sparkle](https://sparkle-project.org) 格式的更新源，应用从 `feed` 下读取它，把 appcast 和安装程序一起上传即可。没有私钥时，`build` 不写 macOS 和 Windows 的 appcast，因为它们只安装签过名的安装程序；Linux 和 Android 应用读到未签名的 appcast 时，打开该 Release 的页面，不安装其中的软件包。

`-release-notes notes.md` 把一份 Markdown 格式的更新说明（例如 changelog 中该版本的一节）写进每个 appcast，渲染为 HTML，文件里原有的 HTML 不保留。Sparkle 和 WinSparkle 在更新对话框中显示它，Linux 和 Android 的更新提示把它作为文本显示在版本号下方，最多 1,500 个字符；应用通过 `core.UpdateCheck.Notes` 读取。

| 目标 | direct 构建的更新方式 |
| --- | --- |
| macOS | `build` 打进应用的 Sparkle 每天检查，提示新版本，下载磁盘映像，校验签名，安装并重启应用；默认的应用菜单里有「检查更新…」，自己设置菜单的应用用 `updater.Check` 加上这一项 |
| Windows | 放在可执行文件旁的 WinSparkle 同样如此，WinSparkle 有该语言时用应用启动时显示的语言，并静默运行安装程序，由它启动新版本 |
| Linux、Android | 应用读取自己的 appcast，用户选择更新后将签名软件包流式下载到磁盘并校验，同时通过 `updater.Status` 与平台任务进度反馈进度，再通过 `pkexec dpkg`、`pkexec pacman`（`.pkg.tar.gz`/`.pkg.tar.zst`）、原子替换 AppImage 后重启，或交给 Android 的软件包安装器；其余安装方式或未签名的 appcast 改为打开该 Release 的页面 |
| iOS | 应用查询负责更新它的 App Store，并打开其中的页面 |

已发布的独立网页应用通过 `updater.Check(cx)` 比较当前版本与重新获取的 `nsgo.json`，确认后重新加载；版本号不变但构建文件变化也能被发现。此路径不需要 appcast 密钥；显式的 `none`/`steam` 渠道仍禁用检查，嵌入宿主自行管理重新加载。小程序使用平台的更新管理器，下载准备就绪后才重启。这些目标在应用调用 updater 时检查，小程序的检查和下载时机由平台决定，不提供自动检查偏好的设置。自行处理 `cx.CheckForUpdates` 时，用 `UpdateCheck.Restart` 判断可通过重启应用的更新；平台可能不提供版本名称。

### 渠道

渠道决定由谁更新应用。`-channel` 在单次构建中替换 `updates.channel`，所以同一个项目可以为每个渠道各构建一次：

| 渠道 | 用于 | 构建出的包 |
| --- | --- | --- |
| `direct` | GitHub、网站，以及直接安装 Release 文件的 Homebrew cask 和 winget | 按上表自行更新 |
| `store` | App Store、Mac App Store、Microsoft Store、Google Play、Flathub 和其他应用商店 | 即[商店包](#商店包)，不带自行下载安装的更新器；iOS 和 macOS 无需密钥，查询各自的 App Store，Google Play 安装的应用可调用 Play 的原生更新流程 |
| `steam` | Steam | 生成由 Steam 更新的 [depot 目录](#steam-depot) |
| `none` | Linux 发行版，以及重新打包应用的人 | 不检查更新 |

应用商店会拒绝自行更新的应用，所以上传 `store` 构建，不要上传 direct 构建。包含 macOS 或 Windows 安装程序的每次 direct 发布还会写出 Homebrew cask（`dist/releases/homebrew/<name>.rb`，声明 `auto_updates true` 及已构建磁盘映像的校验和与下载地址）和 winget 多文件清单（`dist/releases/winget/<id>.yaml`、`<id>.installer.yaml` 和 `<id>.locale.en-US.yaml`，对应已构建的 NSIS 安装程序）。凡是系统能说明应用由谁安装的地方，应用也会检查：其他商店安装的 Android 应用、Flatpak 或 Snap，以及 TestFlight 构建都由各自的商店更新。Google Play 安装的应用手动调用 `updater.Check` 时，会请求 Play In-App Updates 在允许时提供即时更新流程；同意、下载、安装和重启均由 Play 处理，开发构建不会进入该流程。独立 Android 安装包自带 SDK，[嵌入宿主](embedding.md#android) 则通过 Gradle 提供。

### 在应用中检查

`updater.Check(cx)` 如同“检查更新…”菜单项，检查并显示结果；`updater.CheckInBackground(cx)` 只在有新版本时提示，`updater.CheckDaily(cx)` 也是如此，但每天至多检查一次。`updater.Status(cx)` 在 Linux 和 Android 上读取实时下载与安装进度。`automatic` 开启时，Linux、direct Android 构建及 Apple App Store 构建在启动时和用户回到应用时这样检查；检查失败（例如离线）时，一小时后再试。开发构建从不更新。 在 Steam 构建中，这三个函数不会触发更新检查。

`updater.CapabilityOf(cx)` 无需网络请求即可说明此副本由谁更新：`ManagedSelf`、`ManagedPage`、`ManagedDevelopment`、`ManagedChannel`、`ManagedStore`（`Store` 给出商店名称），或 `ManagedUnavailable`。开发版本、禁用的渠道和商店安装会显示各自的原因；只有更新源错误、已打包的更新组件加载失败等实际故障才设置 `core.UpdateCheck.Err`。

在绑定中读取 `updater.Status(cx)`，即可跟踪 `Capability`、`AutomaticChecks`、`AutomaticDownloads`、`Available`、`Notes` 和 `LastCheck`，在 Linux 和 Android 上还能跟踪更新的 `Phase`、`Loaded` 和 `Total`（进度条可用 `Fraction()`）。`updater.SetAutomaticChecks(cx, on)` 保存用户的选择，并在运行时改变每日检查；Sparkle 和 WinSparkle 使用各自的设置，Linux、Android 和 iOS 使用私有存储分区。`updater.SetAutomaticDownloads(cx, on)` 仅支持 macOS，初始值来自 `updates.automatic_downloads`；其他平台报告 false 并忽略该设置。不支持更新或由外部分发渠道管理的版本将两个设置都报告为 false。WinSparkle 在发现更新的回调后读取 appcast，取得状态所需的版本说明，安装仍由 WinSparkle 决定。Linux 在启动时确认 Debian 或 Arch 软件包是否拥有可执行文件，以及应用是否运行于 AppImage；这些副本报告 `ManagedSelf`，其他未受支持的软件包或解压副本在首次检查之前就会报告 `ManagedPage`。

TSX 应用从 `nsgo/updater` 导入对应接口：`checkForUpdate`、`checkInBackground`、`checkDaily`、`capability`、响应式的 `status`、`setAutomaticChecks` 与 `setAutomaticDownloads`，在相同的平台更新器上运行。沙箱中的插件默认不可导入 `nsgo/updater`，除非宿主在 `Sandbox.Modules` 中明确授予。

## 登录时启动

`desktop.SetLaunchAtLogin(cx, on)` 通过平台的登录机制登记应用，`desktop.LaunchAtLogin(cx, done)` 读取状态。当前工具构建的 MSIX 会自动声明一个默认禁用的启动任务；启用时遵循用户在“启动应用”中的开关和管理员策略。普通 Windows 和 Linux 安装仍使用 Run 注册表项和 XDG 自启动文件，macOS 使用应用包的原生登录服务。

Flatpak 请求 Background portal，可能出现授权提示，无需开放宿主配置目录。随后读取状态会等待原生响应。该 portal 没有只读的自启动状态查询接口：Flatpak 只能返回本次运行中最后一次确认的结果，收到响应前为 false，无法获知应用外的改动，也无法在下次运行时恢复状态。

由外部工具打包的 Snap 需要在应用上声明自启动文件名：

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo 把该文件写到 `$SNAP_USER_DATA/.config/autostart`，由 snapd 通过应用的包装命令启动。`desktop.LaunchedAtLogin(cx)` 在应用构建前区分登录启动，也能识别 MSIX 的 StartupTask 激活。

## 文件类型

`file_types` 登记应用能打开的文档：macOS 上从访达、程序坞和“打开方式”打开，Windows 上通过 Windows 安装程序或 MSIX 出现在资源管理器的“打开方式”里，Linux 上通过 Debian、Arch、AppImage 和 Flatpak 包的桌面项登记，iOS 上通过“打开方式”导入：

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # 默认为 <id>.<第一个扩展名>；用别人的 ID 则导入该类型
    # icon: assets/Flow.icns       # macOS 文档图标；也可用正方形 PNG
    # role: viewer                 # 默认为 editor
    # conforms: [public.json]      # 默认为 public.data
    # mime: [application/json]     # 已有的 MIME 类型；省略时 Linux 自行推断
```

Windows 安装程序把应用加进“打开方式”，不替换用户的默认程序，并在升级和卸载时移除自己的登记。Linux 用固定的表查出常见扩展名的 MIME 类型；应用自有类型中表里没有的扩展名得到 `application/x-<类型 ID>` 和一份共享 MIME-info 定义。`mime` 改用已有的类型；导入的类型若有表里没有的扩展名，必须写它。只运行 AppImage 不会登记任何东西，要由桌面集成工具安装它的桌面项和定义。

应用用 `desktop.OnOpenFiles` 接收这些文件，在 Windows 和 Linux 上也包括应用运行时再次启动所带的文件，在 iOS 上包括场景收到的文档。启动应用时带来的文件会等到第一个处理函数注册：

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

在 Windows 和 Linux 上，无论是首次启动还是应用运行时再次启动，NSGo 都会先移除自己的标志，再扫描第一个 `--` 之前的参数，只把指向现有普通文件的路径（包括本地 `file:` URL）以绝对路径交给处理函数。默认扫描不解析应用的子命令或标志，所以 `app -- editor scene.flow` 中的两个参数都不会被当作文件打开。

如果需要区分文档、子命令和标志的值，可以向 `nsgo.Run` 传入 `nsgo.LaunchFiles(parse)`。解析函数收到第一个 `--` 之前的参数，不含可执行文件名和 NSGo 自己的标志，其中的本地 `file:` URL 已转换为路径；在 Linux 上，其中的链接也会传给它。它返回文件路径，相对路径由 NSGo 在发起启动的进程中按其工作目录解析为绝对路径，再交给正在运行的实例。返回 `nil` 可让本次启动不打开文件；传入 `nsgo.LaunchFiles(nil)` 可完全禁用命令行文件打开，包括系统的“打开方式”，以及在 Windows 和 Linux 上选中最近使用的文件，因为这两者都会带着文件路径重新启动应用。`--` 之后的链接仍会交给 `OnOpenLinks`；在 Windows 上，由链接触发的启动不会打开文件，也不会调用解析函数。

iOS 把普通文档导入为应用自有的临时文件，保留原来的文件名。读取文件提供程序时会在 UI 线程之外协调访问，并在处理函数执行前结束安全作用域。要长期保留，请把导入文件移到 `cx.DataDir()`；编辑只影响副本。iOS 使用应用的文档图标，`icon` 只用于 macOS。App Clip 和 tvOS 包不登记文档类型。文件不会混入 `OnOpenLinks`。

`desktop.AddRecentFile(cx, path)` 记录用户打开过的文档：macOS 上列进程序坞菜单和“文件 › 打开最近使用”，Windows 上列进跳转列表的“最近”，Linux 上记录到桌面的最近使用文件。选中后同样交给这个处理函数。`desktop.ClearRecentFiles` 清除应用自己的登记，Linux 上保留其他应用对同一文件的记录，也遵循 GTK 的历史记录设置。

`desktop.SetDockMenu(cx, items)` 设置应用图标上的操作：macOS 的程序坞菜单、Windows 的跳转列表任务，以及 Linux 的 Ubuntu dock、Plasma 和 Dash to Dock 支持的 quicklist。Linux 需要安装与应用 `id` 匹配的桌面项，支持子菜单、分隔线、勾选和禁用项。菜单属于设置它的作用域；应用各窗口中最后一次设置的菜单生效。

## 链接

`url_schemes` 让应用拥有自己的链接，例如 `myapp://settings`，可以从浏览器、其他应用或 `open`、`start`、`xdg-open` 命令打开它。macOS、iOS 和 Android 应用、Windows 的安装程序和 MSIX 包，以及 Linux 的桌面项（Debian、Arch、AppImage 和 Flatpak 包都带着它）会注册这些链接，卸载时一并移除。

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # 完整应用的 HTTPS 主机
```

应用用 `desktop.OnOpenLinks` 接收这些链接，运行中也能收到：在 Windows 和 Linux 上，第二次启动会把链接交给正在运行的应用后退出。启动应用时带来的链接会等到第一个处理函数注册。任何人都能构造这样的链接，而且在 Windows 和 Linux 上，应用启动时带的任何 URL 都会交给处理函数，所以先检查 scheme，并在链接改变任何东西之前征得用户确认：

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

在 iOS 和 Android 上，应用用 `mobile.OnOpenLinks` 接收启动时和运行中打开的链接。在 iOS 模拟器上可以用 `xcrun simctl openurl booted myapp://settings` 打开，在 Android 上可以用 `adb shell am start -a android.intent.action.VIEW -d myapp://settings` 打开。测试里用 `app.OpenLinks("myapp://settings")` 送入链接。

为 iOS 通用链接声明 `app_links: [links.example.com]`。每项是明确的 DNS 主机名，不包含协议、路径、端口、IP 地址或通配符；名称统一为小写，拒绝重复。工具把 `applinks:<host>` 写入完整应用的 Associated Domains entitlement，包括由 Xcode 自动签名的构建；IPA 的描述文件必须授予它。轻 App 继续使用 `app_clip.domains` 对应的独立 `appclips:` 声明。

每个主机必须在 `https://<host>/.well-known/apple-app-site-association` 提供包含完整应用标识的关联文件；仅配置包元数据不能授权通用链接。[Apple 的关联要求](https://developer.apple.com/documentation/xcode/supporting-associated-domains)介绍服务端配置。模拟器的临时签名不包含受限 developer entitlement，因此 delegate 测试不能证明服务端关联已验证。

在 iOS 上，`mobile.OpenedURL(cx)` 响应式返回最近的轻 App 调用、通用链接或自定义 scheme URL，初始值在根组件挂载前就可读取。自定义 scheme 仍交给 `mobile.OnOpenLinks`，处理函数执行时调用 URL 已更新。文件仍走 `OnOpenFiles`，不会替换调用 URL。Android/Web 的调用链接支持由 #1475 单独跟踪。

## 接收 Android 分享

在 `nsgo.yaml` 中声明应用可以从 Android 分享面板接收的 MIME 类型：

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK 和 App Bundle 都会为单项和多项分享注册这些类型。用 [`mobile.OnShared`](services.md#打开链接与文件) 接收每次分享。

## 接收 iOS 分享

用 UTI 声明分享扩展接收的类型，将网址和文本放在宽泛的文件类型之前：

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # 默认为 group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

工具将 Go 实现的 `<id>.share` 扩展打包进应用。真机运行时由 Xcode 为应用和扩展签名并注册 App Group；构建 IPA 时，`sign.profile` 与 `sign.share_profile` 必须为两者授予同一个 App Group。App Clip、tvOS 和 watchOS 不包含分享扩展。

扩展在把每批最多 128 项、512 MiB 的文件复制到 App Group 时显示应用的图标和名称，然后提示已保存、打开应用即可继续，或说明失败原因，再关闭分享面板。这些文字是 `github.com/nsgo-dev/nsgo/mobile/locales` 的 `shareSaved`、`shareFailed`、`shareTooLarge`、`shareDone` 和 `shareCancel`，按应用目录中最符合用户语言的那种显示；应用的目录可以在这个导入路径下[提供](localization.md#nsgo-自己的文案)它们，用 `{app}` 表示应用名。`mobile.OnShared` 在应用处于活动状态或用户下次打开时接收这些批次；在交付之前，应用或扩展退出不会丢失批次。iOS 没有支持 Share 扩展自动启动或切到主应用的公开 API，因此此流程不会自动打开应用。

## 小程序

```sh
nsgo build -target miniprogram_wechat -run
nsgo dev -target miniprogram_alipay
```

每个目标写出对应平台开发者工具的项目，也放在 `dist/releases/miniprogram/<平台>`，`-run` 和 `dev` 会用该工具打开；`dev` 在你保存时重新构建，工具随之刷新：

| 目标 | 平台 | 工具 |
| --- | --- | --- |
| `miniprogram_wechat` | 微信 | [微信开发者工具](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html)，需开启服务端口（设置 → 安全设置） |
| `miniprogram_qq` | QQ | [QQ 小程序开发者工具](https://q.qq.com/wiki/tools/devtool/)，限 macOS |
| `miniprogram_alipay` | 支付宝 | [支付宝小程序开发者工具](https://opendocs.alipay.com/mini/ide/download)，限 macOS |
| `miniprogram_douyin` | 抖音及字节系其他应用 | [抖音开发者工具](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download)，限 macOS |

`miniprogram.appid` 按平台（`wechat`、`qq`、`alipay`、`douyin`）设置小程序的 AppID；没有时微信开发者工具以测试号预览，其他工具会要求填写。微信的 `-run` 和 `dev` 每次重新构建都会通过 CLI 关闭并自动打开项目，因此开发者工具会编译最新文件。此流程已用 2.01.2510290 版开发者工具检查。平台的导航栏显示应用的标题；开启 `custom_navigation` 后应用占满页面，安全区让它避开右上角的胶囊按钮。在微信公众平台启用官方「微信同声传译」插件（`wx069ba97219f66d99`）后，可将 `miniprogram.wechat_speech_plugin` 设为插件版本（例如 `"0.3.5"`），在微信的 `app.json` 中声明该插件以启用 `Speak`。应用读到的是手机的操作系统，`Env.Simulated` 为 true，与网页的 `--nsgo-os` 相同：导航栈的页面显示自己的 `Header`，没有系统标题栏代替它。QQ、支付宝和抖音尚未在各自的工具中试过；支付宝暂不支持由应用处理返回、关键帧动画和键盘高度。

小程序为试验性支持。小程序只运行 Go 应用：`build` 会拒绝链接了 `tsx` 的应用（在 `nsgominiprogram` 构建中 `tsx` 入口也会返回 `tsx.ErrUnsupported`），且各平台把应用压缩后的模块限制在 2 MB 以内：基于 `base` 的几个页面的应用放得下，`examples/gallery-miniprogram` 就是一例，用 `ui` 控件的应用暂时放不下，放不下时 `build` 会说明。网页视图（`<web-view>` 必须占满整个页面）、自定义原生组件和着色器（`nsgo_noshader`）在小程序中不可用，会报告 `errors.ErrUnsupported`（`core.CodeUnavailable`）；应用自带字体文件（`loadFontFace`）、`TintColor` 着色图片、偏离基线的行内视图、文本选区与 `<video>` 视频播放已接入四个平台的模板，但尚未在各平台开发者工具中实测。

## 鸿蒙

```sh
nsgo build -target harmonyos -run
```

`harmonyos` 在 `dist/releases` 写出 `<name>-<version>-harmonyos.hap`。引擎以 WebAssembly 运行在 ArkWeb 中，ArkTS 宿主用 ArkUI 视图绘制它挂载的内容，文字、输入框、滚动和对话框都是系统自己的。`PATH` 中有 `hdc` 时，`-run` 把 HAP 安装到连接的设备或模拟器上并启动，`nsgo test -target harmonyos` 使用独立的 `.nsgotest` bundle 标识在模拟器上运行未签名的测试 HAP，并在结束后删除测试 HAP，因此已安装的应用仍然可用。

要从模板编译 ArkTS 宿主并用应用的 `id` 作为包名，请将 `hvigorw` 加入 `PATH`，并将 `OHOS_BASE_SDK_HOME` 设为包含 API 26（`26.0.0`）的 OpenHarmony SDK 路径。模板的编译和目标 SDK 版本都是 `26.0.0`。`build.harmonyos_bundles` 可选 `auto`（默认）、需要 SDK 的 `exact`，或无需 SDK 的 `padded`（将 id 填充到预编译宿主的固定长度）。目标测试使用同一设置，并输出打包时使用的宿主来源。`harmonyos.permissions` 列出应用要申请的 `ohos.permission` 名称，如 `MICROPHONE` 和 `CAMERA`；`widget.title` 是桌面卡片显示的标题。

鸿蒙为预览支持。模拟器可安装未签名的 HAP。[架构说明](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md)列出了预览版已支持的 ArkUI 功能。

### HAP 签名

设置 `harmonyos.signing` 后，构建会用你的 AppGallery Connect 资料为 HAP 签名。直接安装到华为手机时，使用覆盖该设备的调试证书和 profile。发布时使用发布资料。[华为签名指南](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

路径相对于 `nsgo.yaml`。在环境中设置 `NSGO_HARMONY_KEYSTORE_PASSWORD` 和 `NSGO_HARMONY_KEY_PASSWORD`。签名使用 SDK 的 `hap-sign-tool.jar`，并从 `JAVA_HOME` 或 `PATH` 找到 Java。构建保留应用的完整 `id`，使其与 profile 的包名匹配，因此 `auto` 模式签名也需要 SDK 和 `hvigorw`。在应用目录运行 `nsgo doctor` 可检查签名配置和 profile 包名，无需密码。`build -run` 会把已签名的 HAP 交给 `hdc` 安装。

## 签名

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # 为 macOS 应用签名，省略时为临时签名
  profile: assets/AppStore.mobileprovision  # 为 iOS、tvOS 或 watchOS 壳 IPA 签名
  keystore: assets/release.p12              # 与 key_alias 一起为 APK 签名
  certificate: assets/codesign.pfx          # 为 Windows 应用及其安装包签名
  # watch_profile: assets/Watch.mobileprovision      # 为独立手表 IPA 中的 <id>.watchkitapp 签名（通配符描述文件时可省略）
  # widgets_profile: assets/Widgets.mobileprovision  # iOS 扩展的描述文件；Mac App Store 构建使用 macOS 描述文件
  # share_profile: assets/Share.mobileprovision      # 为 IPA 中的分享扩展签名
  # clip_profile: assets/Clip.mobileprovision        # 为 IPA 中的轻 App 签名
```

密钥库的密码来自 `NSGO_KEYSTORE_PASSWORD` 和 `NSGO_KEY_PASSWORD`。`-team` 用于为 iPhone 包签名。命令行可用 `-profile`、`-watch-profile`、`-widgets-profile`、`-share-profile`、`-clip-profile` 和 `-macos-profile` 替换应用、手表应用、小组件扩展、分享扩展、轻 App 和 Mac App Store 的描述文件，`-installer` 替换 Mac Installer Distribution 身份。

对于 `-target watchos`，`nsgo build` 会保留用于 `-run` 真机安装的独立 `<name>.app`，同时写出 `<name>.ipa`（并复制到 `dist/releases/<slug>-<version>-watchos.ipa`），内含 Xcode 的 watch-only iOS 壳（`ITSWatchOnlyContainer`）、嵌套的手表应用（`<id>.watchkitapp`）和 `WatchKitSupport2/WK`。上传 App Store Connect 时，为 `<id>` 设置 `sign.profile` 并为 `<id>.watchkitapp` 设置同一团队的 `sign.watch_profile`（或使用同时覆盖两者的通配符 `sign.profile`），构建会校验两份描述文件并按由内向外的顺序签名。

### 为 Windows 包签名

Authenticode 标识 Windows 下载的发布者；[SmartScreen 另行检查其信誉](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation)。`sign.certificate` 是一个 `.pfx`，为可执行文件、命令行伴随程序、应用资源里自带的程序与库、安装包和其中的卸载器、以及 Store 渠道构建的 MSIX 签名；密码来自 `NSGO_CERTIFICATE_PASSWORD`。签名在 Go 中生成，与 `signtool` 的结果相同，因此在 Mac 上不需要 Windows SDK：

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # 为签名加时间戳的 RFC 3161 服务器
```

`sign.timestamp_url` 默认为 DigiCert 的服务器；设为 `none` 则不加时间戳，签名随证书到期而失效。证书在硬件令牌或云服务中时，改用一条命令签名，`%1` 是待签文件，`build` 对上面每个文件都运行它：

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` 会检查命令留下的嵌入式 Authenticode 签名：即使命令成功退出，只要应用可执行文件、命令行伴随程序、PE 资源或安装程序仍未签名，构建就会停止。

安装包内的卸载器在嵌入前签名，与应用和安装程序使用同一 `sign.certificate` 或 `sign.sign_command`。命令行可用 `-certificate`、`-sign-command` 和 `-timestamp-url` 指定这些值。

### 公证

经 Apple 公证的应用在 Mac 上下载后打开时不会出现 Gatekeeper 警告。用 Developer ID 签名，并指定 notarytool 存在钥匙串中的凭据：

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # 上面的钥匙串配置；也可用 -notarize hello
```

之后 `build` 会以强化运行时签名，提交磁盘映像，等待 Apple 的结果（通常几分钟），并把公证票据装订到磁盘映像和应用上；被拒时会打印 Apple 的日志。在 CI 中可用 `NSGO_NOTARY_KEY`、`NSGO_NOTARY_KEY_ID` 和 `NSGO_NOTARY_ISSUER`（App Store Connect API 密钥的 `.p8` 文件、ID 和 issuer）代替钥匙串配置。强化运行时默认禁止使用麦克风、摄像头、日历和定位，`apple.info` 含 `NSMicrophoneUsageDescription`、`NSCameraUsageDescription`，或日历、提醒事项、定位的用途说明时，`build` 会为应用声明相应权限。

## 小组件与实时活动

`build` 和 `dev` 会用 Xcode 的 Swift 编译器把绘制应用的小组件和实时活动的扩展编进 macOS 和 iOS 包，不需要单独的步骤。在 iOS 上，应用与小组件共享一个 App Group：用 `-run` 装到 iPhone 时，Xcode 会为两者签名并注册它；打 IPA 时需要为 `<id>` 和 `<id>.widgets` 都开启它，并用 `sign.widgets_profile` 为扩展签名。Android 独立 APK 和 AAB 会根据 `widgets` 包含 App Widget 提供程序与资源，由预编译的 Java 运行时绘制时间线，应用构建无需 SDK 或 Java 编译器。Android 16 把实时活动显示为 Live Update，不需要扩展。[小组件](widgets.md)和[实时活动](live-activities.md)介绍它们的配置和 API。

## Android App Links

`app_links` 声明哪些 HTTPS 主机的链接可以打开完整 Android 应用：

```yaml
app_links: [example.com, shop.example.com]
```

APK 和 App Bundle 为每个主机声明带有 `autoVerify` 的可浏览 `ACTION_VIEW` 过滤器。只填写 DNS 主机名，不带协议、路径、端口、通配符或 IP 地址。在 `https://<host>/.well-known/assetlinks.json` 提供应用包名和签名证书指纹，Android 验证关联后才把链接交给应用；工具不会发布关联文件，配置方式见 [Android 验证指南](https://developer.android.com/training/app-links/verify-applinks)。嵌入式 Android 宿主自行声明过滤器，并把接受的链接交给它的 `NsgoView`。

`mobile.OpenedURL(cx)` 在根组件第一次运行前就能读到调用链接，另一个链接打开运行中的应用时也会变化；`mobile.OnOpenLinks` 仍会收到每个接受的链接。整页 Web 应用通过 `mobile.OpenedURL` 读取当前页面地址，包括浏览器历史和片段变化；嵌入其他页面的应用不读取宿主页面的地址。还需要由应用写入地址时，使用 [`cx.AppURL`](addresses.md)。

## 轻 App（App Clip）

轻 App 是 iOS 应用中的一小部分，用户从链接、App Clip 码或 NFC 标签打开它，无需安装应用。`app_clip` 把它编进 iOS 包，它有自己的 main 包，只链接自己显示的内容：

```yaml
app_clip:
  main: ./clip              # 轻 App 的 main 包，默认为应用自己的
  domains: [example.com]    # 哪些域名的链接打开它
  # name: Hello Clip        # 默认为 "<name> Clip"
  # id: dev.example.hello.Clip  # 默认为 <id>.Clip
  # minimum: "17.0"         # 默认 16.0；17.0 在只从链接打开时允许 100 MB
  # notifications: true     # 请求一天内的通知
  # location: true          # 让轻 App 确认打开它的位置
```

轻 App 用 `mobile.OpenedURL` 读取打开它的链接，再从另一个链接打开时它随之变化；`mobile.IsAppClip` 说明代码是否作为轻 App 运行。系统下载的轻 App 最大 15 MB，iOS 17 起只从链接打开时最大 100 MB，超出时 `build` 会拒绝；链接 `ui` 的轻 App 约 11 MB。`dev -target ios_simulator -clip https://example.com/order?table=12` 在模拟器中单独运行轻 App，如同从该链接打开；`-target ios` 则在 iPhone 上运行，并打印该链接的二维码：在“设置 → 开发者 → Local Experiences”中登记链接后，用相机扫码。如果开发符号使轻 App 超出二维码调用的大小限制，请使用 `-release`。Apple 只为 Apple Developer Program 的团队签名轻 App，个人团队不行。

`dev -target ios` 和 `build -run -target ios` 也会把轻 App 保留在完整应用中：Xcode 用独立目标签名轻 App，在签名应用前将它嵌入。自动签名需要 Xcode 中已登录的付费团队账号，并为应用和轻 App 各自提供描述文件。上架 App Store 时需要为 `<id>` 开启 App Clips，用 `sign.clip_profile` 为轻 App 签名，并在这些域名上提供 apple-app-site-association 文件。仓库中的 `examples/appclip` 是一个咖啡馆，它的轻 App 在桌边点单。

要把订单等本地数据交给完整应用，在 `app_clip` 之外显式设置应用组：

```yaml
apple:
  app_group: group.dev.example.hello
```

轻 App 和完整应用随后通过应用组容器共享 `cx.DataDir()` 和 `cx.Storage()`。完整应用启动时可读取轻 App 写入的数据目录文件和键值记录；`cx.LogsDir()` 跟随数据目录，两者的缓存仍各自独立。Xcode 签名为两个目标声明该应用组；使用描述文件时，为两个 App ID 启用同一组，并在 `sign.profile` 和 `sign.clip_profile` 中授予它。缺少授权会拒绝签名，无法访问容器则停止启动。宿主显式指定的数据目录仍优先。

未设置 `apple.app_group` 时，两者各自使用沙盒存储。启用该设置不会迁移此前保存在沙盒中的数据，仅有小组件的应用也保持原有存储位置。共享密钥应保存在钥匙串中，不要放入明文存储。咖啡馆示例会持久保存轻 App 的订单，并在完整应用中显示。

在轻 App 中由用户主动触发 `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)`，可请求 StoreKit 推荐它对应的完整应用。`AppClipOverlayBottomRaised` 为底栏留出空间。返回的函数关闭该请求；作用域清理也会关闭它，旧请求不会关闭新请求。在原生 iOS 轻 App 之外调用不产生效果。App Store 决定能否加载和显示推荐，因此这个调用不报告推荐已显示或应用已安装。轻 App 的任务应在不安装完整应用时也能完成。[Apple 的浮层说明](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## 嵌入其他应用

`-embed` 把应用打包给你自己的 iOS 或 Android 应用使用：一个 XCFramework（加 `-dynamic` 时由动态框架组成）或 AAR，通过其中的 `NSGoView` 或 `NsgoView` 显示应用。Go 桌面程序用 `nsgo.NewView` 显示应用，网页则用站点的 `nsgo.js`，其主机为页面所在的主机，或 `nsgo.yaml` 中 `web.host` 指定的主机。仓库中的 `examples/embed-*` 分别给出了示例；宿主侧见[嵌入](embedding.md)。
