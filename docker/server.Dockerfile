# syntax=docker/dockerfile:1
FROM golang:1.27-bookworm AS helper
WORKDIR /src
COPY go.mod ./
COPY cmd/probe/ cmd/probe/
COPY cmd/whisper/ cmd/whisper/
RUN CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /probe ./cmd/probe \
    && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /whisper-entrypoint ./cmd/whisper

FROM intel/deep-learning-essentials:2026.2.0-devel-ubuntu24.04 AS deps
SHELL ["/bin/bash", "-o", "pipefail", "-c"]
ARG BUILD_DATE
# The toolkit is already installed. Use only Ubuntu for OS dependencies.
RUN rm -rf /var/lib/apt/lists/* \
    && test -s /etc/apt/sources.list.d/ubuntu.sources \
    && printf '%s\n' 'Dir::Etc::sourcelist "sources.list.d/ubuntu.sources";' 'Dir::Etc::sourceparts "-";' > /etc/apt/apt.conf.d/99ubuntu-only \
    && apt-get update && apt-get install -y --no-install-recommends \
    git cmake ninja-build python3 ca-certificates libssl-dev ocl-icd-libopencl1 \
    libavcodec-dev libavformat-dev libavutil-dev libswresample-dev

ADD --checksum=sha256:38c2585bc01b62e011cc1678e090be68ed1574c7a9fc9d775b09cb6ebd041427 https://registrationcenter-download.intel.com/akdlm/IRC_NAS/46452a4a-7b7f-49f2-be4c-602a900180bb/intel-onednn-2026.1.0.625_offline.sh /tmp/onednn.sh
RUN bash /tmp/onednn.sh -s -a --silent --eula accept \
    && rm -f /tmp/onednn.sh
COPY scripts/install-drivers.py /install-drivers.py
COPY .build/drivers.json /drivers.json
# Install the matched vendor stack even if the toolkit carries a newer GMM revision.
RUN python3 /install-drivers.py /drivers.json \
    && apt-get -o Dpkg::Options::="--force-overwrite" install -y --allow-downgrades /tmp/debs/*.deb \
    && rm -rf /tmp/debs /var/lib/apt/lists/*

FROM deps AS llama-build
ARG LLAMA_SOURCE_SHA
WORKDIR /src
RUN git init -q && git remote add origin https://github.com/ggml-org/llama.cpp.git \
    && git fetch --depth 1 origin "$LLAMA_SOURCE_SHA" && git checkout -q FETCH_HEAD \
    && test "$(git rev-parse HEAD)" = "$LLAMA_SOURCE_SHA"
RUN source /opt/intel/oneapi/setvars.sh --force \
    && cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
      -DCMAKE_C_COMPILER=icx -DCMAKE_CXX_COMPILER=icpx \
      -DBUILD_SHARED_LIBS=OFF -DGGML_BACKEND_DL=OFF \
      -DGGML_SYCL=ON -DGGML_SYCL_F16=ON -DGGML_SYCL_DNN=ON -DGGML_NATIVE=OFF \
      -DLLAMA_BUILD_TESTS=OFF \
      -DLLAMA_BUILD_UI=OFF -DLLAMA_USE_PREBUILT_UI=OFF \
    && cmake --build build --target llama-server --parallel 1

FROM deps AS whisper-build
ARG WHISPER_SOURCE_SHA
WORKDIR /src
RUN git init -q && git remote add origin https://github.com/ggml-org/whisper.cpp.git \
    && git fetch --depth 1 origin "$WHISPER_SOURCE_SHA" && git checkout -q FETCH_HEAD \
    && test "$(git rev-parse HEAD)" = "$WHISPER_SOURCE_SHA"
COPY patches/whisper-empty-vad-language.patch /tmp/whisper-empty-vad-language.patch
COPY patches/whisper-empty-vad-auto-language.patch /tmp/whisper-empty-vad-auto-language.patch
COPY scripts/apply_whisper_vad_fix.py /tmp/apply_whisper_vad_fix.py
RUN python3 /tmp/apply_whisper_vad_fix.py "$WHISPER_SOURCE_SHA" /tmp/whisper-empty-vad-language.patch /tmp/whisper-empty-vad-auto-language.patch
# Keep the CPU audio decoder on GCC. The Intel build returned silence for
# multipart MP3 uploads. Test the exact object that goes into whisper-server.
COPY docker/check-audio.cpp /tmp/check-audio.cpp
RUN g++ -std=c++17 -O2 -fPIC -ffunction-sections -fdata-sections -DWHISPER_COMMON_FFMPEG \
      -Iinclude -Iggml/include -Iexamples -c examples/common-whisper.cpp -o /tmp/audio.o \
    && g++ -std=c++17 -Wl,--gc-sections /tmp/check-audio.cpp /tmp/audio.o -o /tmp/check-audio \
    && /tmp/check-audio samples/jfk.wav samples/jfk.mp3 \
    && grep -qx '    common-whisper.cpp' examples/CMakeLists.txt \
    && sed -i 's|^    common-whisper.cpp$|    /tmp/audio.o|' examples/CMakeLists.txt
RUN source /opt/intel/oneapi/setvars.sh --force \
    && cmake -S . -B build -G Ninja -DCMAKE_BUILD_TYPE=Release \
      -DCMAKE_C_COMPILER=icx -DCMAKE_CXX_COMPILER=icpx \
      -DBUILD_SHARED_LIBS=OFF -DGGML_BACKEND_DL=OFF \
      -DGGML_SYCL=ON -DGGML_SYCL_F16=OFF -DGGML_SYCL_DNN=ON -DGGML_NATIVE=OFF \
      -DWHISPER_BUILD_TESTS=OFF -DWHISPER_BUILD_IS_DEV=OFF -DWHISPER_COMMON_FFMPEG=ON \
    && cmake --build build --target whisper-server --parallel 1
COPY --from=llama-build /src/build/bin/llama-server build/bin/
COPY --from=llama-build /src/LICENSE /licenses/LICENSE.llama
COPY scripts/collect-rootfs.py /collect-rootfs.py
RUN source /opt/intel/oneapi/setvars.sh --force \
    && python3 /collect-rootfs.py build/bin /final llama-server whisper-server \
    && cp /licenses/LICENSE.llama /drivers.json /final/licenses/

FROM scratch
ARG LLAMA_SOURCE_SHA
ARG WHISPER_SOURCE_SHA
ARG LLAMA_VERSION
ARG WHISPER_VERSION
ARG INPUTS_FP
LABEL org.opencontainers.image.revision="$LLAMA_SOURCE_SHA" \
      llama-build.llama.revision="$LLAMA_SOURCE_SHA" \
      llama-build.llama.version="$LLAMA_VERSION" \
      llama-build.whisper.revision="$WHISPER_SOURCE_SHA" \
      llama-build.whisper.version="$WHISPER_VERSION" \
      llama-build.inputs="$INPUTS_FP"
COPY --from=whisper-build /final/ /
COPY --from=helper /probe /app/probe
COPY --from=helper /whisper-entrypoint /app/whisper-entrypoint
ENV HOME=/home/runtime \
    XDG_CACHE_HOME=/home/runtime/.cache \
    LD_LIBRARY_PATH=/app:/opt/intel/oneapi/compiler/latest/lib:/opt/intel/oneapi/mkl/latest/lib:/opt/intel/oneapi/mkl/latest/lib/intel64:/opt/intel/oneapi/tbb/latest/lib \
    ONEAPI_DEVICE_SELECTOR=level_zero:0 \
    LLAMA_ARG_HOST=127.0.0.1 LLAMA_ARG_PORT=9668
USER 1000:1000
WORKDIR /app
ENTRYPOINT ["/app/llama-server"]
HEALTHCHECK CMD ["/app/probe"]
