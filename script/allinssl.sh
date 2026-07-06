#!/bin/bash

# Detect language
LANG=${LANG:-en_US}
if [[ $LANG == zh_* ]]; then
    LANG="zh"
else
    LANG="en"
fi

# Bilingual helper
bilingual() {
    if [ "$LANG" = "zh" ]; then
        echo "$2"
    else
        echo "$1"
    fi
}

# 设置工作目录
WORK_DIR="/www/allinssl"

# 检查工作目录是否存在
if [ ! -d "$WORK_DIR" ]; then
  bilingual "Directory $WORK_DIR does not exist, creating..." "目录 $WORK_DIR 不存在，正在创建..."
  mkdir -p "$WORK_DIR"
fi

# 切换到工作目录
cd "$WORK_DIR" || exit

# 检查二进制文件是否存在
BINARY_FILE="allinssl"
if [ ! -f "$BINARY_FILE" ]; then
  bilingual "Binary file $BINARY_FILE does not exist. Please ensure it is compiled and placed in $WORK_DIR." "二进制文件 $BINARY_FILE 不存在，请确保已编译并放置在 $WORK_DIR 目录下。"
  exit 1
fi

if [ $# -eq 0 ]; then
  if [ "$LANG" = "zh" ]; then
    echo "=========== ALLinSSL 控制台 ==========="
    echo "1: 启动服务"
    echo "2: 停止服务"
    echo "3: 重启服务"
    echo "4: 修改安全入口"
    echo "5: 修改用户名"
    echo "6: 修改密码"
    echo "7: 修改端口"
    echo "8: 关闭web服务"
    echo "9: 开启web服务"
    echo "10: 重启web服务"
    echo "11: 关闭后台自动调度"
    echo "12: 开启后台自动调度"
    echo "13: 重启后台自动调度"
    echo "14: 关闭https"
    echo "15: 获取面板地址"
    echo "16: 修复/更新ALLinSSL到最新版本（文件覆盖安装）"
    echo "17: 卸载ALLinSSL"
    echo "========================================"
    read -p "请输入操作编号 (1-17): " user_input
  else
    echo "=========== ALLinSSL Console ==========="
    echo "1:  Start service"
    echo "2:  Stop service"
    echo "3:  Restart service"
    echo "4:  Set secure entry"
    echo "5:  Set username"
    echo "6:  Set password"
    echo "7:  Set port"
    echo "8:  Stop web service"
    echo "9:  Start web service"
    echo "10: Restart web service"
    echo "11: Stop background scheduler"
    echo "12: Start background scheduler"
    echo "13: Restart background scheduler"
    echo "14: Disable HTTPS"
    echo "15: Get panel address"
    echo "16: Update ALLinSSL to latest version (overwrite install)"
    echo "17: Uninstall ALLinSSL"
    echo "========================================="
    read -p "Enter operation number (1-17): " user_input
  fi

  if [[ ! "$user_input" =~ ^([1-9]|1[0-7])$ ]]; then
    bilingual "Invalid operation number: $user_input" "❌ 非法操作编号：$user_input"
    exit 1
  fi

  set -- "$user_input"
fi

function update_allinssl() {
  CN_CHECK=$(curl -sS --connect-timeout 10 -m 10 https://api.bt.cn/api/isCN)
    if [ "${CN_CHECK}" == "True" ];then
      node_host="https://allinssl.bt.cn"
    else
        node_host="https://node1.allinssl.com"
    fi
    ARCH=$(uname -m)
    if [[ "$ARCH" == "x86_64" ]]; then
        local url="${node_host}/bin/allinssl-Linux-x86_64.tar.gz"
    elif [[ "$ARCH" == "aarch64" ]]; then
        local url="${node_host}/bin/allinssl-Linux-aarch64.tar.gz"
    else
        bilingual "Unsupported architecture: $ARCH" "不支持$ARCH"
        exit 1
    fi
    local target_dir="${WORK_DIR}"
    local temp_file=$(mktemp)
    local original_filename temp_file
    # 创建目录
    create_directory() {
        echo -e "${BLUE}${GEAR} Creating directory...${NC}"
        ${SUDO} mkdir -p "$target_dir" || {
            echo -e "${RED}${CROSS} Error: Failed to create directory $target_dir${NC}"
            exit 1
        }
    }

    # 下载文件
    download_file() {
        echo -e "${BLUE}${DOWNLOAD} Downloading from $url...${NC}"

        # 获取原始文件名（去除URL参数）
        original_filename=$(basename "$url" | cut -d '?' -f1)
        [[ -z "$original_filename" ]] && {
            echo -e "${RED}${CROSS} Error: Cannot determine filename from URL${NC}"
            exit 1
        }

        temp_file="${temp_dir}/${original_filename}"

        wget --no-check-certificate -O "$temp_file" "$url" || {
            echo -e "${RED}${CROSS} Error: Download failed${NC}"
            exit 1
        }

        echo -e "${BLUE}⚙️ 保存文件名: ${original_filename}${NC}"
    }

    # 解压文件
    extract_file() {
        echo -e "${BLUE}${PACKAGE} Extracting to $target_dir...${NC}"
        case "$temp_file" in
            *.tar.gz|*.tgz)
                ${SUDO} tar xzf "$temp_file" -C "$target_dir"
                ;;
            *.zip)
                ${SUDO} unzip -q "$temp_file" -d "$target_dir"
                ;;
            *)
                echo -e "${RED}${CROSS} $(bilingual "Unsupported compression format: ${temp_file##*.}" "不支持的压缩格式: ${temp_file##*.}")${NC}"
                exit 1
                ;;
        esac || {
            echo -e "${RED}${CROSS} $(bilingual "Extraction failed, please check file integrity" "解压失败，请检查文件完整性")${NC}"
            exit 1
        }
    }

    set_cloudc() {
        echo -e "${BLUE}${GEAR} Setting up ALLinSSL...${NC}"
        chmod 755 "$target_dir/allinssl"
        chmod +x "$target_dir/allinssl"
        chmod 755 "$target_dir/allinssl.sh"
        chmod +x "$target_dir/allinssl.sh"
        ln -s "$target_dir/allinssl.sh" /usr/bin/allinssl
        cd $target_dir || exit 1
        allinssl 3
    }

    # 清理临时文件
    cleanup() {
        rm -f "$temp_file"
        echo -e "${GREEN}${CLEAN} Temporary files cleaned${NC}"
    }

    # 执行安装流程
    if create_directory && download_file && extract_file; then
        set_cloudc
        cleanup
        echo -e "${GREEN}${CHECK} Successfully installed to $target_dir${NC}"
        return 0
    else
        cleanup
        exit 1
    fi
}

function get_pack_manager(){
	if [ -f "/usr/bin/yum" ] && [ -d "/etc/yum.repos.d" ]; then
		PM="yum"
	elif [ -f "/usr/bin/apt-get" ] && [ -f "/usr/bin/dpkg" ]; then
		PM="apt-get"
	fi
}

function should_set_firewall() {
    if [ "${PM}" = "apt-get" ]; then
        # 检查 ufw 是否已启用
        if command -v ufw &>/dev/null; then
            ufw_status=$(ufw status | grep -i "Status: active")
            if [ -n "$ufw_status" ]; then
                return 0
            fi
        else
            return 1
        fi
    else
        # 检查 firewalld 是否已启用
        if systemctl is-active --quiet firewalld; then
            return 0
        else
            return 1
        fi
        # 检查 iptables 服务是否已启用
        if [ -f "/etc/init.d/iptables" ]; then
            iptables_status=$(service iptables status | grep 'not running')
            if [ -z "${iptables_status}" ]; then
                return 0
            fi
        else
            return 1
        fi
    fi
    return 1
}

function set_firewall(){
	sshPort=$(cat /etc/ssh/sshd_config | grep 'Port '|awk '{print $2}')
	if [ "${PM}" = "apt-get" ]; then
		apt-get install -y ufw
		if [ -f "/usr/sbin/ufw" ];then
			ufw allow 22/tcp
			ufw allow ${panelPort}/tcp
			ufw allow ${sshPort}/tcp
			ufw status
			echo y|ufw enable
			ufw default deny
			ufw reload
		fi
	else
		if [ -f "/etc/init.d/iptables" ];then
			iptables -I INPUT -p tcp -m state --state NEW -m tcp --dport 22 -j ACCEPT
			iptables -I INPUT -p tcp -m state --state NEW -m tcp --dport ${panelPort} -j ACCEPT
			iptables -I INPUT -p tcp -m state --state NEW -m tcp --dport ${sshPort} -j ACCEPT
			iptables -A INPUT -p icmp --icmp-type any -j ACCEPT
			iptables -A INPUT -s localhost -d localhost -j ACCEPT
			iptables -A INPUT -m state --state ESTABLISHED,RELATED -j ACCEPT
			iptables -P INPUT DROP
			service iptables save
			sed -i "s#IPTABLES_MODULES=\"\"#IPTABLES_MODULES=\"ip_conntrack_netbios_ns ip_conntrack_ftp ip_nat_ftp\"#" /etc/sysconfig/iptables-config
			iptables_status=$(service iptables status | grep 'not running')
			if [ "${iptables_status}" == '' ];then
				service iptables restart
			fi
		else
			AliyunCheck=$(cat /etc/redhat-release|grep "Aliyun Linux")
			[ "${AliyunCheck}" ] && return
			yum install firewalld -y
			systemctl enable firewalld
			systemctl start firewalld
			firewall-cmd --set-default-zone=public > /dev/null 2>&1
			firewall-cmd --permanent --zone=public --add-port=22/tcp > /dev/null 2>&1
			firewall-cmd --permanent --zone=public --add-port=${panelPort}/tcp > /dev/null 2>&1
			firewall-cmd --permanent --zone=public --add-port=${sshPort}/tcp > /dev/null 2>&1
			firewall-cmd --reload
		fi
	fi
}

# 判断特殊操作
if [ "$1" == "16" ]; then
  bilingual "Preparing to update ALLinSSL..." "⚠️ 正在准备执行 ALLinSSL 更新操作..."
  bilingual "Continue update? (y/n): " "是否继续更新？(y/n): " | read -p "" confirm
  if [[ "$confirm" != "y" && "$confirm" != "Y" ]]; then
    bilingual "Update cancelled." "已取消更新操作。"
    exit 0
  fi
  bilingual "Confirmed, executing update..." "✅ 已确认，执行更新操作..."
  update_allinssl
  bilingual "ALLinSSL update complete!" "ALLinSSL 更新完成！"
  exit 0
elif [ "$1" == "17" ]; then
  bilingual "Stopping ALLinSSL service..." "⚠️ 正在停止 ALLinSSL 服务..."
  "./$BINARY_FILE" 2
  bilingual "Preparing to uninstall ALLinSSL..." "⚠️ 正在准备执行 ALLinSSL 卸载操作..."
  bilingual "Confirm uninstall ALLinSSL? This will remove all components and is irreversible! (y/n): " "是否确认卸载 ALLinSSL？这将删除相关组件，此操作不可逆！(y/n): " | read -p "" confirm
  if [[ "$confirm" != "y" && "$confirm" != "Y" ]]; then
    bilingual "Uninstall cancelled." "已取消卸载操作。"
    exit 0
  fi

  bilingual "Confirmed, executing uninstall..." "✅ 已确认，执行卸载操作..."
  rm -rf "$WORK_DIR"
  rm -f /usr/bin/allinssl
  rm -f /usr/bin/aisl
  bilingual "ALLinSSL uninstall complete!" "ALLinSSL 卸载完成！"
  exit 0
elif [ "$1" == "7" ]; then
  "./$BINARY_FILE" "$@"

  panelPort=$("./$BINARY_FILE" 15 | grep -o ":[0-9]\+" | grep -o "[0-9]\+" | head -n 1)
  bilingual "Detected new port: ${panelPort}" "检测到新的端口: ${panelPort}"

  get_pack_manager
  if should_set_firewall; then
      bilingual "Opening port ${panelPort}..." "正在放行端口 ${panelPort}..."
      set_firewall
  fi

  bilingual "Port changed and firewall updated!" "✅ 端口修改并放行完成！"
  exit 0
elif [ "$1" == "status" ]; then
  exit 0
fi

# 运行二进制文件
"./$BINARY_FILE" "$@"