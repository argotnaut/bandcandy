FROM goreleaser/goreleaser-cross:v1.25.7-v2.13.3
RUN apt-get -y update
RUN apt-get install -y gcc libc6-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config

