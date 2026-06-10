#!/bin/sh
# Install & configure OpenSSH server inside a container image.
#
# Portability:
#   - POSIX sh only (runs in bash / dash / busybox ash).
#   - Package managers: apt-get, apk, dnf, yum, zypper.
#   - Tolerates minimal images (busybox passwd fallback when no chpasswd).
#   - Idempotent: short-circuits when sshd is already installed.
#
# Env tunables (build-time):
#   SSH_PASSWORD   root password to set (default: "password")
#   SSH_PORT       sshd listen port     (default: 22)
#
# Optional: place `authorized_keys` next to this script (same COPY dir). It is
# installed to /root/.ssh/authorized_keys so you can ssh -i ~/.ssh/id_ed25519 root@host.
#
# NOTE: must run as root.

set -eu

SSH_PASSWORD="${SSH_PASSWORD:-password}"
SSH_PORT="${SSH_PORT:-22}"

log() { printf '[ssh_plugin/install] %s\n' "$*"; }

# --------------------------------------------------------------------------- #
# 1) Install openssh-server (and friends) if not already present.
# --------------------------------------------------------------------------- #
if command -v sshd >/dev/null 2>&1; then
    log "sshd already present, skipping package installation"
else
    if command -v apt-get >/dev/null 2>&1; then
        export DEBIAN_FRONTEND=noninteractive
        # Work around slow/unreachable deb.debian.org by switching to a China mirror.
        # Set APT_MIRROR_HOST= (empty) at build time to keep the default Debian mirror.
        APT_MIRROR_HOST="${APT_MIRROR_HOST-mirrors.aliyun.com}"
        if [ -n "$APT_MIRROR_HOST" ]; then
            for f in /etc/apt/sources.list /etc/apt/sources.list.d/debian.sources; do
                if [ -f "$f" ]; then
                    # For Debian Stretch (9) - EOL, remove security/updates repos and use archive only
                    if grep -q "stretch" "$f" 2>/dev/null; then
                        # Remove security and updates lines, use only main archive
                        sed -i \
                            -e '/stretch\/updates/d' \
                            -e '/stretch-updates/d' \
                            -e '/security.debian.org/d' \
                            -e "s|deb.debian.org/debian|archive.debian.org/debian|g" \
                            -e "s|mirrors.aliyun.com/debian|archive.debian.org/debian|g" "$f"
                        log "apt configured for archive.debian.org (Debian Stretch EOL)"
                    else
                        sed -i \
                            -e "s|deb.debian.org|${APT_MIRROR_HOST}|g" \
                            -e "s|security.debian.org|${APT_MIRROR_HOST}|g" "$f"
                        log "apt mirror set to ${APT_MIRROR_HOST}"
                    fi
                fi
            done
        fi
        apt-get update
        apt-get install -y --no-install-recommends openssh-server ca-certificates wget curl git bash
        rm -rf /var/lib/apt/lists/*

    elif command -v apk >/dev/null 2>&1; then
        # alpine: `shadow` provides chpasswd/usermod; openssh-keygen for ssh-keygen -A
        apk add --no-cache openssh openssh-keygen shadow ca-certificates wget curl git bash

    elif command -v dnf >/dev/null 2>&1; then
        dnf install -y openssh-server openssh-clients wget curl git bash
        dnf clean all

    elif command -v yum >/dev/null 2>&1; then
        yum install -y openssh-server openssh-clients wget curl git bash
        yum clean all

    elif command -v zypper >/dev/null 2>&1; then
        zypper --non-interactive install openssh wget curl git bash
        zypper clean -a || true

    else
        log "ERROR: no supported package manager (apt/apk/dnf/yum/zypper); cannot install sshd" >&2
        exit 1
    fi
fi

# --------------------------------------------------------------------------- #
# 1b) Ensure a Node.js runtime is available (for JS/TS eval repos).
#     Idempotent: skips if node already present. Installs the distro's packaged
#     Node + npm so the version is deterministic per base image across rebuilds.
#     Set INSTALL_NODE=0 (build-time) to skip for non-JS images.
# --------------------------------------------------------------------------- #
INSTALL_NODE="${INSTALL_NODE:-1}"
if [ "$INSTALL_NODE" = "1" ] && ! command -v node >/dev/null 2>&1; then
    if command -v apk >/dev/null 2>&1; then
        apk add --no-cache nodejs npm
    elif command -v apt-get >/dev/null 2>&1; then
        export DEBIAN_FRONTEND=noninteractive
        apt-get update
        apt-get install -y --no-install-recommends nodejs npm
        rm -rf /var/lib/apt/lists/*
    elif command -v dnf >/dev/null 2>&1; then
        dnf install -y nodejs npm && dnf clean all
    elif command -v yum >/dev/null 2>&1; then
        yum install -y nodejs npm && yum clean all
    elif command -v zypper >/dev/null 2>&1; then
        zypper --non-interactive install nodejs npm && zypper clean -a || true
    fi
    if command -v node >/dev/null 2>&1; then
        log "Node.js runtime installed: $(node -v 2>/dev/null), npm $(npm -v 2>/dev/null)"
    else
        log "WARNING: Node.js install attempted but node still not found" >&2
    fi
fi

# --------------------------------------------------------------------------- #
# 1c) Pre-download Trae server package to avoid slow SSH transfer on first connect.
#     Set INSTALL_TRAE=0 (build-time) to skip.
# --------------------------------------------------------------------------- #
INSTALL_TRAE="${INSTALL_TRAE:-1}"
if [ "$INSTALL_TRAE" = "1" ]; then
    TRAE_VERSION="1146106025986_3"
    TRAE_PKG="Trae CN-linux-x64-${TRAE_VERSION}.tar.gz"
    TRAE_URL="https://lf-cdn.trae.com.cn/obj/trae-com-cn/pkg/server/releases/stable/3a8e3517ea975b9df5cb385a6aca1a5622c423b2/linux-debian10/${TRAE_PKG}"

    mkdir -p /tmp
    if command -v wget >/dev/null 2>&1; then
        log "Pre-downloading Trae server package (${TRAE_PKG})..."
        wget -q -O "/tmp/${TRAE_PKG}" "${TRAE_URL}" 2>/dev/null || log "WARNING: Trae pre-download failed" >&2
        if [ -f "/tmp/${TRAE_PKG}" ]; then
            log "Trae server package cached at /tmp/${TRAE_PKG}"
        fi
    fi
fi

# --------------------------------------------------------------------------- #
# 2) Ensure runtime directories exist.
# --------------------------------------------------------------------------- #
mkdir -p /var/run/sshd /root/.ssh
chmod 700 /root/.ssh

plugin_root=$(dirname "$0")
plugin_root=$(CDPATH= cd "$plugin_root" && pwd)
if [ -f "$plugin_root/authorized_keys" ] && [ -s "$plugin_root/authorized_keys" ]; then
    cp "$plugin_root/authorized_keys" /root/.ssh/authorized_keys
    chmod 600 /root/.ssh/authorized_keys
    log "installed /root/.ssh/authorized_keys from ssh_plugin bundle"
fi

# --------------------------------------------------------------------------- #
# 3) Set root password (with fallback for busybox-only images).
# --------------------------------------------------------------------------- #
if command -v chpasswd >/dev/null 2>&1; then
    printf 'root:%s\n' "${SSH_PASSWORD}" | chpasswd
elif command -v passwd >/dev/null 2>&1; then
    # busybox passwd reads new password twice from stdin
    printf '%s\n%s\n' "${SSH_PASSWORD}" "${SSH_PASSWORD}" | passwd root >/dev/null
else
    log "WARNING: neither chpasswd nor passwd available; root password NOT set" >&2
fi

# --------------------------------------------------------------------------- #
# 4) Write a drop-in sshd config.
#    More robust than sed-ing /etc/ssh/sshd_config directly:
#    - works even if the option isn't present in the main file
#    - survives distro upgrades
#    - ensures main config loads drop-ins on older distros that don't by default
# --------------------------------------------------------------------------- #
mkdir -p /etc/ssh/sshd_config.d
cat > /etc/ssh/sshd_config.d/99-ssh-plugin.conf <<EOF
# Managed by ssh_plugin/install_ssh.sh -- do not edit by hand.
Port ${SSH_PORT}
PermitRootLogin yes
PasswordAuthentication yes
PubkeyAuthentication yes
ClientAliveInterval 30
ClientAliveCountMax 999
TCPKeepAlive yes
EOF
chmod 644 /etc/ssh/sshd_config.d/99-ssh-plugin.conf

if [ -f /etc/ssh/sshd_config ]; then
    # Remove any existing Include directive added by previous runs
    sed -i '/^[[:space:]]*#[[:space:]]*added by ssh_plugin/d' /etc/ssh/sshd_config
    sed -i '/^[[:space:]]*Include[[:space:]]/d' /etc/ssh/sshd_config

    # Test if adding Include directive will work
    printf '\nInclude /etc/ssh/sshd_config.d/*.conf\n' >> /etc/ssh/sshd_config

    if /usr/sbin/sshd -T > /dev/null 2>&1; then
        # Include directive works, add the marker comment
        sed -i '$d' /etc/ssh/sshd_config  # Remove the test line
        printf '\n# added by ssh_plugin\nInclude /etc/ssh/sshd_config.d/*.conf\n' >> /etc/ssh/sshd_config
        log "OpenSSH supports Include directive"
    else
        # Include directive doesn't work, merge config directly
        sed -i '$d' /etc/ssh/sshd_config  # Remove the test line
        log "OpenSSH does not support Include directive, merging config into main file"
        cat >> /etc/ssh/sshd_config <<EOF

# added by ssh_plugin - merged from sshd_config.d/99-ssh-plugin.conf
Port ${SSH_PORT}
PermitRootLogin yes
PasswordAuthentication yes
PubkeyAuthentication yes
ClientAliveInterval 30
ClientAliveCountMax 999
TCPKeepAlive yes
EOF
    fi
fi

# --------------------------------------------------------------------------- #
# 5) Generate host keys (noop if they already exist).
# --------------------------------------------------------------------------- #
ssh-keygen -A >/dev/null 2>&1 || true

# Set default login directory to /app
if [ -d /app ]; then
    echo 'cd /app' >> /root/.bashrc
    log "set default login directory to /app"
fi

log "done: openssh-server ready; root password set, listening on port ${SSH_PORT}"

