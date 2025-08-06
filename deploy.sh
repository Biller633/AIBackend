#!/bin/bash
set -e

# 1. 编译所有应用
make all

# 2. 复制配置文件到 bin/
for app in admin app; do
    config_file="cmd/$app/config.yaml"
    config_dir="cmd/$app/config"
    if [ -f "$config_file" ]; then
        cp "$config_file" bin/
        echo "已复制 $config_file 到 bin/"
    fi
    if [ -d "$config_dir" ]; then
        cp -r "$config_dir" bin/
        echo "已复制 $config_dir 到 bin/"
    fi
done

# 3. 启动所有应用
for app in admin app; do
    exe="bin/$app"
    log="logs/$app.log"
    # 停止旧进程
    if pgrep -f "$exe" > /dev/null; then
        echo "停止旧的 $app 进程..."
        pkill -f "$exe"
        sleep 1
    fi
    echo "启动 $app..."
    nohup "$exe" > "$log" 2>&1 &
    echo "$app 已启动，日志输出到 $log"
done

echo "所有应用已部署并启动。"