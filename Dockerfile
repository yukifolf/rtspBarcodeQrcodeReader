# Use official Go devcontainer base
ARG VARIANT=1.23
FROM mcr.microsoft.com/devcontainers/go:${VARIANT}-bookworm

# Install system dependencies needed for OpenCV
RUN apt-get update && apt-get install -y --no-install-recommends \
    cmake \
    wget \
    unzip \
    pkg-config \
    libgtk-3-dev \
    libavcodec-dev \
    libavformat-dev \
    libswscale-dev \
    libv4l-dev \
    libxvidcore-dev \
    libx264-dev \
    libjpeg-dev \
    libpng-dev \
    libtiff-dev \
    gfortran \
    openexr \
    libatlas-base-dev \
    python3-dev \
    python3-numpy \
    libtbbmalloc2 \
    && rm -rf /var/lib/apt/lists/*

# Install GoCV
RUN go install gocv.io/x/gocv@latest
