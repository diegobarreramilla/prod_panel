# ProdPanel

[Español](../../README.md) · [English](README.en.md) · [Português](README.pt.md) · **中文** · [हिन्दी](README.hi.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [Русский](README.ru.md) · [日本語](README.ja.md) · [한국어](README.ko.md)

把你的开发活动放在桌面壁纸上。一个适用于 Linux 和 Windows 的低调面板，
显示你的工作时长、提交、拉取请求和最近的仓库。

<p>
  <img src="../img/dark.png" width="760" alt="深色主题的磁贴面板，显示示例数据">
</p>
<p>
  <img src="../img/settings.png" width="760" alt="带实时预览的设置窗口">
</p>

- **轻量：** 两个进程合计约 45 MB，空闲时几乎不占 CPU。
- **及时：** 本地变化即时显示；GitHub 每 2 分钟更新一次。
- **私密：** 时长数据只留在你的电脑上，令牌保存在系统密钥环中。
- **随你定制：** 形状、主题、颜色、大小和板块，均可即时预览。
- **支持你的语言：** 西班牙语、英语、葡萄牙语、中文、印地语、法语、德语、俄语、日语和韩语。

## 安装

| 系统 | 安装包 |
|---|---|
| Debian 13、Ubuntu 26.04 及其衍生版 | `.deb` |
| Fedora | `.rpm` |
| 其他任意 Linux | AppImage：赋予执行权限后打开 |
| Windows 10 和 11 | `ProdPanel-Setup.exe` |
| Arch 及其衍生版 | 从源码安装，见下文 |

在正式发布版本之前，安装包可以在 GitHub 的 Actions 标签页中的 “Artifacts” 下载，
也可以用 `make deb`、`make rpm` 或 `make appimage` 生成（需要 Docker）。
使用安装包时，面板会在登录后自动打开；可在 设置 → 系统 中关闭。

### 从源码安装（Arch、CachyOS、EndeavourOS…）

```sh
sudo pacman -S --needed go cmake gcc qt6-declarative qt6-wayland layer-shell-qt kwindowsystem
make install
systemctl --user daemon-reload
systemctl --user enable --now prodpanel prodpanel-ui
~/.local/bin/prodpanel login      # 连接 GitHub
```

更新：`make install && systemctl --user restart prodpanel prodpanel-ui`。

先用虚构数据看看效果：`make demo`。卸载：`make uninstall`。

### 连接 GitHub

点击面板上的提示或运行 `prodpanel login`：它会显示一个代码，在
github.com/login/device 输入即可，无需创建令牌。默认只请求 `read:user`（公开活动）。
对于私有仓库（设置 → 跟踪，或 `prodpanel login --private`），GitHub 只提供 `repo`
权限，它**同时允许写入**；ProdPanel 从不写入。如果你使用 `gh` 并已登录，则无需任何操作；
`prodpanel login --token` 可使用手动创建的令牌。

### 如何阅读

每个磁贴只讲一件事，指向它时会显示详情：

- **时长：** 圆环代表你的每日目标。
- **数据：** 最多四项，可自选。
- **贡献：** 你的 GitHub 贡献日历。
- **待处理：** 需要你处理的事项，按紧急程度排列：CI 失败的 PR、等待你审查的 PR、
  尚未推送的工作，以及你的其他 PR。
- **仓库：** 最近活跃的仓库。
- **任务：** 按优先级和截止时间排列的待办。点圆圈划掉，双击编辑，
  滚轮查看其余，点标题筛选今天、本周或本月。
  也可在终端中：`prodpanel task add "给银行打电话" -p high -d tomorrow`。

几乎所有内容都可以一键在浏览器中打开。

### 设置

在面板上点击右键，点击指向面板时出现的图标，或在应用菜单中搜索 “ProdPanel”。

## 桌面环境

| | 状态 |
|---|---|
| KDE Plasma 6（Wayland） | 已测试 |
| Hyprland、Sway、Niri、X11 | 应该可用；未测试 |
| GNOME（Wayland） | 普通窗口：无法固定在桌面背景上 |
| macOS、Windows | 计划中：[还缺什么](../DISTRIBUCION.md#windows-y-macos) |

## 时长如何计算

这是一个估算值。它统计在你的仓库中保存文件、使用 git 以及 VS Code 中的活动。
间隔不到 10 分钟的信号算作同一段时间；更长的停顿不计入，同时在两个项目上工作也不会重复计算。
只阅读代码而不做任何修改可能不会被记录，而向你的仓库写入文件的程序可能会增加时长。

## 更多

其余文档为西班牙语。

[配置](../CONFIGURACION.md) · [架构](../ARQUITECTURA.md) · [添加语言和磁贴](../EXTENDER.md) · [计划与阶段](../PLAN.md) · [分发](../DISTRIBUCION.md) · [安装计划](../PLAN_INSTALACION.md) · [集成](../INTEGRACIONES.md) · [分支与 PR](../CONTRIBUIR.md) · MIT 许可证
