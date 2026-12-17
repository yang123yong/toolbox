# Toolbox 工具箱 — Ubuntu 22.04 (x64) 打包与运行指南

> 本文档记录了如何将基于 **Go + Wails v2 + Vue 3** 的工具箱打包为 **Linux x64 (amd64)** 可执行程序，并在 **Ubuntu 22.04 LTS** 桌面环境下正常运行的完整流程与避坑注意事项。

---

## 📌 核心背景与原理解析

1. **为什么不能在 Windows 上直接编译 Linux 版？**
   * Wails 在 Windows 下使用的是系统内置的 WebView2（基于纯 Go 调用，无需 CGO）。
   * 但在 **Linux 下，Wails 必须依赖系统的 GTK3 和 WebKitGTK 库**，底层强制启用 **CGO** 进行原生 C/C++ 动态链接。
   * 因此，交叉编译必须在具备 **Linux GCC 编译器、Linux Glibc、GTK3 及 WebKitGTK 开发头文件** 的环境下完成。

2. **为什么推荐以 `ubuntu:22.04` 镜像作为基础底座？**
   * **Glibc 版本对齐**：Ubuntu 22.04 系统的 Glibc 为 `2.35`。如果在更高版本（如 Debian 12 的 Glibc 2.36 或 Ubuntu 24.04）中编译，打出来的包拷贝到 Ubuntu 22 运行时会直接报 `version GLIBC_2.36 not found` 崩溃。
   * **动态库版本对齐**：Ubuntu 22 默认绑定 WebKitGTK 4.0 API（`libwebkit2gtk-4.0-37`），容器与目标机完全同源，零动态库冲突。

---

## 一、 构建打包流程（使用 Docker）

### 1. 确认构建文件 `Dockerfile.build`

在项目根目录下创建（或确认已有）`Dockerfile.build` 文件，内容如下：

```dockerfile
FROM ubuntu:22.04

# 避免 apt 交互式弹窗提问卡住
ENV DEBIAN_FRONTEND=noninteractive

# 1. 安装构建依赖、CGO 编译工具链与 Ubuntu 22 原生 WebKitGTK 4.0
RUN apt-get update && apt-get install -y \
    build-essential \
    pkg-config \
    libgtk-3-dev \
    libwebkit2gtk-4.0-dev \
    curl \
    git \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# 2. 安装 Node.js 24.x
RUN curl -fsSL https://deb.nodesource.com/setup_24.x | bash - \
    && apt-get install -y nodejs \
    && rm -rf /var/lib/apt/lists/*

# 3. 安装 Go 1.26 (官方 Linux amd64 预编译包，与 go.mod 保持一致)
RUN curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz | tar -C /usr/local -xz
ENV PATH="/usr/local/go/bin:${PATH}"
ENV GOPATH="/go"
ENV PATH="${GOPATH}/bin:${PATH}"

# 4. 配置国内 Go 代理与 npm 镜像（避免容器内构建网络被墙超时）
ENV GOPROXY="https://goproxy.cn,direct"
RUN npm config set registry https://registry.npmmirror.com

# 5. 安装与项目 go.mod 一致的 Wails CLI
RUN go install github.com/wailsapp/wails/v2/cmd/wails@v2.11.0

WORKDIR /app
CMD ["wails", "build", "-platform", "linux/amd64"]
```

---

### 2. 构建打包 Docker 镜像

在 WSL / Linux / Windows 终端进入项目根目录：

```bash
docker build -f Dockerfile.build -t toolbox-builder .
```

> **说明**：首次构建镜像需要下载 WebKitGTK 和 Go/Node 环境，大约需要几分钟；构建完成后，该镜像约为 2.0GB，保存在本地充当“打包工厂”。

---

### 3. 挂载代码并执行正式打包

构建出镜像后，运行以下命令启动容器进行编译：

```bash
# 标准打包命令（挂载当前目录）
docker run --rm -v "$PWD":/app toolbox-builder
```

#### 💡 常见打包排错与技巧：
* **前端依赖报错（如 `@esbuild/linux-x64 missing`）**：
  若在 Windows 宿主机上生成过 `frontend/node_modules`，可能缺少 Linux 原生包。可以使用 `-clean` 清理参数运行：
  ```bash
  docker run --rm -v "$PWD":/app toolbox-builder wails build -clean -platform linux/amd64
  ```
* **查看更详细构建日志**：
  ```bash
  docker run --rm -v "$PWD":/app toolbox-builder wails build -v 2 -platform linux/amd64
  ```

---

### 4. 获取编译产物

打包成功后，控制台会输出：
```text
SUCCESS - Application built: /app/build/bin/toolbox
```
在你的宿主机项目目录中，编译产物位于：
`build/bin/toolbox`（单文件二进制，大小约为 30MB ~ 60MB）。

---

## 二、 在 Ubuntu 22.04 目标机上部署与运行

将生成的单个可执行文件 `toolbox` 拷贝到 Ubuntu 22.04 目标机器。

### 1. 目标机安装运行时依赖

Ubuntu 22.04 默认系统不一定预装 WebKit 引擎，在目标机上执行一次以下命令即可：

```bash
sudo apt update
sudo apt install -y libgtk-3-0 libwebkit2gtk-4.0-37
```

---

### 2. 赋予执行权限并启动

从外部拷贝或通过网络传输的文件默认通常没有执行权限，需要先赋权：

```bash
chmod +x ./toolbox

# 直接启动
./toolbox
```

---

## 三、 Ubuntu 22 常见避坑指南（Wayland / 显卡兼容）

Ubuntu 22.04 桌面版默认采用 **GNOME + Wayland** 显示协议。由于工具箱包含**无边框窗口 (Frameless)** 和**桌宠透明通道**，偶发可能遇到以下情况：

### 1. 窗口闪烁 / 白屏 / 显卡硬件渲染冲突
* **原因**：WebKitGTK 的硬件加速在部分集成显卡或虚拟机/NVIDIA 驱动下与 Wayland 合成器发生冲突。
* **解决方式**：启动时关闭硬件合成模式：
  ```bash
  WEBKIT_DISABLE_COMPOSITING_MODE=1 ./toolbox
  ```

### 2. 无边框窗口拖动异常 / 透明通道发黑
* **原因**：Wayland 下客户端装饰与透明窗口支持不一。
* **解决方式**：强制使用 X11 兼容后端运行：
  ```bash
  GDK_BACKEND=x11 ./toolbox
  ```

---

## 四、 推荐做法：生产级一键启动脚本与桌面图标

### 1. 编写开箱即用启动脚本 `start.sh`

在目标机 `toolbox` 同级目录下创建 `start.sh`：

```bash
#!/bin/bash
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# 环境变量：确保兼容性与窗口透明渲染
export GDK_BACKEND=x11
export WEBKIT_DISABLE_COMPOSITING_MODE=1

exec "$DIR/toolbox" "$@"
```
赋权：
```bash
chmod +x start.sh
```

---

### 2. 添加到 Ubuntu 应用菜单（.desktop 快捷方式）

在 `~/.local/share/applications/toolbox.desktop` 写入：

```ini
mkdir -p ~/.local/share/applications
cat > ~/.local/share/applications/toolbox.desktop <<'EOF'
[Desktop Entry]
Version=1.0
Name=Toolbox 工具箱
Comment=全能开发者工具箱
Exec=/真实路径/start.sh
Icon=/真实路径/appicon.png
Terminal=false
Type=Application
Categories=Development;Utility;
EOF
chmod +x ~/.local/share/applications/toolbox.desktop
update-desktop-database ~/.local/share/applications/
```

保存后，按键盘 `Super` 键（Windows 键）搜索即可找到 **Toolbox 工具箱**，点击即可直接运行！
