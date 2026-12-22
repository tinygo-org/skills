FROM buildpack-deps:trixie-curl AS crush
ARG CRUSH_VERSION=1.1.0
WORKDIR /tmp/crush
RUN case "$(dpkg --print-architecture)" in amd64) arch=x86_64 ;; *) arch=arm64 ;; esac \
	&& file="crush_${CRUSH_VERSION}_Linux_${arch}.tar.gz" \
	&& url="https://github.com/charmbracelet/crush/releases/download/v${CRUSH_VERSION}" \
	&& curl -fsSLO "$url/$file" \
	&& curl -fsSLO "$url/checksums.txt" \
	&& grep " ${file}\$" checksums.txt | sha256sum -c - \
	&& tar -xzf "$file" --strip-components=1

FROM buildpack-deps:trixie-curl AS claude
ARG CLAUDE_VERSION=2.1.355
ENV HOME=/home/tinygo
RUN curl -fsSL https://claude.ai/install.sh | bash -s "$CLAUDE_VERSION"

FROM tinygo/tinygo:0.45.0
USER root
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ca-certificates curl qemu-system-arm qemu-system-riscv \
	&& rm -rf /var/lib/apt/lists/* \
	&& install -d -o tinygo -g tinygo /work
COPY --from=crush /tmp/crush/crush /usr/local/bin/crush
COPY --from=claude --chown=tinygo:tinygo /home/tinygo/.local /home/tinygo/.local
USER tinygo
ENV PATH="/home/tinygo/.local/bin:/home/tinygo/go/bin:${PATH}"
WORKDIR /work
