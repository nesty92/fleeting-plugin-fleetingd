#cloud-config
package_update: true
package_upgrade: true
disable_root: true
ssh_pwauth: false
packages:
  - ufw
  - fail2ban
  - ca-certificates
  - curl
runcmd:
  # Ubuntu's default, so a job can strace the processes it starts.
  - sysctl -w kernel.yama.ptrace_scope=1
  - echo "kernel.yama.ptrace_scope = 1" > /etc/sysctl.d/cve202646333.conf

  # Mitigate Dirty Frag
  - echo "blacklist esp4" > /etc/modprobe.d/df-mitigation.conf
  - echo "blacklist esp6" >> /etc/modprobe.d/df-mitigation.conf
  - echo "blacklist rxrpc" >> /etc/modprobe.d/df-mitigation.conf
  - echo "install esp4 /bin/false" >> /etc/modprobe.d/df-mitigation.conf
  - echo "install esp6 /bin/false" >> /etc/modprobe.d/df-mitigation.conf
  - echo "install rxrpc /bin/false" >> /etc/modprobe.d/df-mitigation.conf
  - rmmod esp4 esp6 rxrpc 2>/dev/null

  # Firewall
  - ufw default deny incoming
  - ufw enable

  # fail2ban
  - systemctl enable fail2ban

  # Fast SSH logins: no motd scripts, some of them Python and half a second
  # a login between them, and the ubuntu user's systemd instance kept
  # running rather than started by each first login.
  - chmod -x /etc/update-motd.d/*
  - loginctl enable-linger ubuntu

{{- if not .SkipGitlabRunner}}
  # Install latest GitLab runner so artifacts can be pulled
  - curl -L "https://packages.gitlab.com/install/repositories/runner/gitlab-runner/script.deb.sh" | os=ubuntu dist=noble bash
  - apt install -y gitlab-runner
{{- end}}

  # CUSTOM COMMANDS START

  # runcmd is one shell script and goes on past a failing line: after each
  # command, its exit status goes to the console, where the plugin finds it.
{{range $n, $command := .ExtraCommands}}
  - {{$command}}
  - 's=$?; [ $s -eq 0 ] || echo "{{$.FailedMarker}} {{$n}} $s" > /dev/hvc0 2>/dev/null || true'
{{end}}

  # CUSTOM COMMANDS END

  # Reset cloudinit so each machine gets a fresh SSH key
  - cloud-init clean --logs --machine-id --seed --configs all
  - shutdown -hP now