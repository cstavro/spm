FROM mcr.microsoft.com/devcontainers/dotnet:2-10.0-noble

RUN apt-get update \
    && apt-get -y install \
        curl \
        libdbus-1-3 \
        ripgrep \
    && apt-get clean \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir /mnt/opencode-workspace \
    && chown vscode:vscode /mnt/opencode-workspace

ARG GO_VERSION=1.26.2
ARG TARGETARCH
ENV GO_ARCH=linux-${TARGETARCH}

RUN wget https://go.dev/dl/go${GO_VERSION}.${GO_ARCH}.tar.gz -P /tmp/ \
    && tar -C /usr/local -xzf /tmp/go${GO_VERSION}.${GO_ARCH}.tar.gz \
    && rm /tmp/go${GO_VERSION}.${GO_ARCH}.tar.gz

USER vscode
