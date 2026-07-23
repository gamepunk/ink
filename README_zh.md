# ink

电子阅读器命令行工具箱。在终端里管理高亮笔记、生成屏保、转换格式、维护 Kindle 设备。

[![CI](https://github.com/gamepunk/ink-cli/actions/workflows/ci.yaml/badge.svg)](https://github.com/gamepunk/ink-cli/actions/workflows/ci.yaml)

```sh
ink stats "My Clippings.txt"
ink screensaver "正在阅读" dark
ink convert cbz-to-epub 漫画.cbz 漫画.epub
```

## 安装

### Homebrew
```sh
brew install gamepunk/ink-cli/ink
```

### Go
```sh
go install github.com/gamepunk/ink-cli/cmd/ink@latest
```

### 二进制文件
从 [Releases](https://github.com/gamepunk/ink-cli/releases) 下载对应平台的包。

| 平台 | 架构 |
|------|------|
| macOS | amd64 (Intel 芯片), arm64 (Apple Silicon M 系列) |
| Linux | amd64, arm64, 386, armv6, armv7 |
| Windows | amd64, 386 |

## 命令

### 设备
```sh
ink device                        # 显示已连接的阅读器信息（型号、固件、存储）
```

### 高亮笔记
```sh
ink parse <文件>                  # 解析 My Clippings.txt → markdown
ink stats <文件>                  # 阅读统计
ink export <文件> -f csv          # 导出 CSV
```

### Kindle 工具
```sh
ink screensaver <文字> [风格]     # dark | light | warm（黑暗/浅色/暖色）
ink ss install <文件>             # 复制屏保到 Kindle
ink clean [路径]                   # 清理孤立的 SDR 文件夹（自动检测 Kindle）
```

### 固件管理
```sh
ink firmware list                 # 列出所有 Kindle 型号及最新固件
ink firmware check                # 检测已连接设备是否需要更新
ink firmware history              # 列出已连接设备的所有固件版本
ink firmware download             # 在浏览器中打开固件下载页
ink firmware download --version 5.18.4  # 下载指定版本
```

### 格式转换
```sh
ink convert epub-to-kepub <输入> <输出>   # EPUB → KEPUB（Kobo 增强排版）
ink convert cbz-to-epub <输入> <输出>     # 漫画 CBZ → EPUB
ink cover extract <epub文件> [输出]       # 提取 EPUB 封面
ink cover replace <epub文件> <图片> [输出] # 替换 EPUB 封面
ink unpack <文件>                          # 解包 AZW3/MOBI/KFX
```

### 网络
```sh
ink fetch <网页地址> [输出.epub]   # 网页 → EPUB
ink download <古腾堡编号>          # 从 Project Gutenberg 下载免费书
```

### 命令别名
`parse` = `highlights`  ·  `cv` = `convert`  ·  `ss` = `screensaver`  ·  `dl` = `download`

## 开发

```sh
make build       # 编译
make test        # 运行测试
make vet         # 静态检查
make release     # 交叉编译所有平台 → dist/
```

### 发布流程

```sh
git tag v0.1.0
git push origin v0.1.0
```

推送 `v*` 标签后，GitHub Actions 自动调用 GoReleaser 编译全平台二进制、创建 Release、更新 Homebrew 源——全程自动化。

## 架构

```
cmd/ink/main.go          # 入口（3 行）
internal/
├── cli/                  # Cobra 命令层（参数解析、输出格式化）
├── kindle/               # Kindle 逻辑 + kindle.yaml（固件与型号数据库）
├── ebook/                # 电子书操作（EPUB、CBZ、MOBI、AZW3）
├── gutenberg/            # Project Gutenberg 下载
├── ereader/              # 多品牌设备抽象层（Kindle、Kobo 等）
└── platform/             # 跨平台路径与字体
```

## 为什么选 ink

- **单文件二进制** — 约 5 MB，零运行时依赖
- **跨平台** — macOS、Linux、Windows（amd64、arm64、386、arm）
- **可脚本化** — 管道输出，适合自动化
- **隐私优先** — 一切在本地运行
- **Cobra 驱动** — 每个命令都有 `--help`，支持 shell 自动补全，子命令结构清晰
- **多品牌** — ereader 抽象层已支持 Kindle，Kobo 框架就绪

## License

MIT
