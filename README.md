# NeOmega Go 插件示例

本仓库使用 NeOmega Go 插件 SDK，包含菜单、命令回包、数据包监听和区块读取四个示例。第一次使用可以从复读机开始。如果已有对应平台的 `repeater.a` 和 `repeater.json`，可直接[安装插件](#安装插件)。

## 编译复读机

安装 Go 1.21 或更高版本，然后克隆示例仓库。[Go 安装说明](https://go.dev/doc/install)

```sh
git clone https://github.com/OmineDev/neomega-dynamic-components.git
cd neomega-dynamic-components
```

从下表选择运行 OMG 的平台，在仓库根目录执行对应命令。首次编译时，Go 会下载 SDK、其他依赖以及所需的工具链。例如在 Windows 上为 Linux 服务器编译，运行 `.\build.cmd linux`。

| OMG 运行平台 | macOS / Linux 终端 | Windows PowerShell / CMD | 生成的归档 |
| --- | --- | --- | --- |
| Linux amd64 | `./build.sh linux` | `.\build.cmd linux` | `buildenv/linux-amd64/repeater.a` |
| Windows amd64 | `./build.sh windows` | `.\build.cmd windows` | `buildenv/windows-amd64/repeater.a` |
| macOS arm64（Apple 芯片） | `./build.sh macos` | `.\build.cmd macos` | `buildenv/darwin-arm64/repeater.a` |
| Android arm64 | `./build.sh android` | `.\build.cmd android` | `buildenv/android-arm64/repeater.a` |

编译成功后，终端会显示 `SDK 工具链` 和归档输出路径。配套配置是 [repeater.json](repeater/repeater.json)。

## 安装插件

先启动一次**支持 Go 对象归档插件（`.a`）的配套 OMG**，记下启动时选择的存储目录。桌面端默认目录名为 `neomega_storage`，指定过 `--storage-root` 就用指定的目录。默认配置下，里面能找到 `config/neomega框架配置.json`。

用文件管理器打开这个存储目录。按下图复制文件，缺少 `lang/DynamicLoader` 时创建它。若在另一台电脑上编译，把这两个文件传到 OMG 所在设备再放入对应位置。

```text
neomega_storage/                 ← 启动时选定的存储目录
├── lang/
│   └── DynamicLoader/
│       └── repeater.a           ← 对应目标平台的归档
└── config/
    └── repeater.json            ← 从示例的 repeater 目录复制
```

首次安装可直接使用原样的 JSON。确认顶层的 `"名称": "repeater.a"` 与归档文件名一致，`"来源": "DynamicLoader"`，`"是否禁用": false`。如果自定义过框架的存储布局，按「存储和日志配置」中设置的配置目录和语言目录放置。只安装可信来源的归档，插件代码会在 OMG 进程内运行。

## 验证与配置

在 **OMG 正在运行的终端**输入 `reload`，等 Frame 重载完成。默认日志会出现下面两行的提示。

```text
成功加载组件: [repeater.a]
扣r和复读机交互
```

在同一个终端输入 `r hello`。默认配置下会看到：

```text
[repeater] 2401PT: hello喵喵~
```

现在可以试着改配置。打开**存储目录中**的 `config/repeater.json`，在 `配置` 里把 `口癖` 的值改成 `"！"`。保存后再次执行 `reload`，等插件启动，再输入 `r hello`。回复应变成 `2401PT: hello！`。以后更新插件时，替换 `.a` 并保留自己的 JSON。要停用插件，将顶层的 `是否禁用` 改为 `true` 后重载。

## 其他示例

| 插件 | 试一试 |
| --- | --- |
| [repeater](repeater/) | 在终端输入 `r hello` 复读消息，单独输入 `r` 会等待下一条输入。 |
| [command_reply](command_reply/) | 在终端输入 `command-reply list`，查看游戏命令的返回值。 |
| [packet_listener](packet_listener/) | 在游戏里发一条普通聊天消息，在终端查看发送者和消息内容。 |
| [chunk_reader](chunk_reader/) | 在终端输入 `read-chunk`，读取机器人位置处的方块。 |

要编译其他示例，在本仓库根目录指定包名即可。例如，`./build.sh -package ./command_reply linux` 会生成 `buildenv/linux-amd64/command_reply.a`，配套配置是 [command_reply.json](command_reply/command_reply.json)。

## 常见问题

| 看到的现象 | 先检查什么 |
| --- | --- |
| 找不到 `go`、`build.sh` 或 `build.cmd` | 安装 Go 后重开终端。在包含两个构建脚本和 `repeater/` 的示例目录运行命令。如果 `./build.sh` 提示权限不足，可用 `sh ./build.sh linux`，末尾换成你的目标。 |
| 下载 SDK 或 Go 工具链失败 | 运行 `go env GOPROXY` 查看模块代理，确认网络可访问该代理后重新执行构建命令。 |
| `reload` 后没有出现 `[repeater.a]` 加载记录 | 检查这一次启动使用的存储目录、配置文件是否以 `.json` 结尾，以及 `来源`、`是否禁用` 的值。 |
| 出现 `load component [repeater.a]` 错误 | 先看同一条错误里的文件路径。文件存在时，核对 OMG 的平台、架构和配套 SDK，用对应示例脚本重新编译。 |
| 显示加载成功，但输入 `r hello` 没有回复 | 等待插件启动提示，在 OMG 终端输入 `?` 查看菜单。若改过 `配置.终端触发词`，用自己的触发词替换 `r`。 |
