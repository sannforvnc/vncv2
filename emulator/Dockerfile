FROM debian:bookworm-slim AS build
RUN apt-get update && apt-get install -y --no-install-recommends ant openjdk-17-jdk-headless
COPY source/ /src/
WORKDIR /src
RUN ant
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends openjdk-17-jre xvfb x11vnc socat fonts-dejavu-core x11-utils && rm -rf /var/lib/apt/lists/* && install -d -o 10001 -g 10001 /rms
COPY --from=build /src/build/freej2me.jar /src/LICENSE /opt/
COPY run.sh /opt/run.sh
COPY jarcheck /opt/jarcheck
ENV DISPLAY=:1 HOME=/tmp
USER 10001:10001
WORKDIR /rms
ENTRYPOINT ["sh","/opt/run.sh"]
