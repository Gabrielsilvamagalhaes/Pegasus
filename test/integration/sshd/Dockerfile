# The SSH server the integration tests run against. It is built and started by
# test/integration/harness.go and is never published beyond 127.0.0.1.
FROM debian:trixie-slim

# Fixed, obvious and only valid inside this container. The harness passes it.
ARG TEST_PASSWORD

# The host keys made by the package are removed: every container makes its own.
RUN apt-get update \
    && apt-get install -y --no-install-recommends openssh-server bash zsh sudo socat procps \
    && rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_*

# pwuser logs in with a password, keyuser with a key only, sudouser is in the
# sudo group (which asks for the password) and zshuser has zsh as login shell.
# The empty .zshrc keeps zsh from starting its first-run questionnaire.
RUN test -n "$TEST_PASSWORD" \
    && for name in pwuser keyuser sudouser zshuser; do useradd --create-home --shell /bin/bash "$name"; done \
    && usermod --shell /usr/bin/zsh zshuser \
    && usermod --append --groups sudo sudouser \
    && for name in pwuser sudouser zshuser; do echo "$name:$TEST_PASSWORD" | chpasswd; done \
    && usermod --password '*' keyuser \
    && install -o zshuser -g zshuser /dev/null /home/zshuser/.zshrc

COPY sshd_config /etc/ssh/sshd_config
COPY entrypoint.sh /usr/local/bin/entrypoint.sh

EXPOSE 22
ENTRYPOINT ["sh", "/usr/local/bin/entrypoint.sh"]
