#!/bin/bash

# Install Whisper.cpp for AutoClipper
echo "Installing Whisper.cpp..."

# Create whisper directory
mkdir -p whisper.cpp
cd whisper.cpp

# Clone whisper.cpp repository
if [ ! -d ".git" ]; then
    echo "Cloning whisper.cpp repository..."
    git clone https://github.com/ggerganov/whisper.cpp.git .
fi

# Build whisper.cpp
echo "Building whisper.cpp..."
# Try make directly first (fallback method)
if ! make main; then
    echo "Direct make failed, trying with cmake..."
    # Install cmake if needed on macOS
    if command -v brew >/dev/null 2>&1; then
        echo "Installing cmake via brew..."
        brew install cmake
    fi
    # Try cmake build
    if command -v cmake >/dev/null 2>&1; then
        cmake -B build
        cmake --build build --config Release
        cp build/bin/main ./main 2>/dev/null || cp build/main ./main 2>/dev/null || echo "Could not copy main executable"
    else
        echo "❌ cmake not available and make failed"
        exit 1
    fi
fi

# Create models directory
mkdir -p models

# Download medium model (better accuracy)
if [ ! -f "models/ggml-medium.bin" ]; then
    echo "Downloading medium model..."
    bash ./models/download-ggml-model.sh medium
fi

echo "Whisper.cpp installation completed!"
echo "Model location: $(pwd)/models/ggml-medium.bin"
echo "Executable location: $(pwd)/build/bin/whisper-cli"

# Test installation
if [ -f "./build/bin/whisper-cli" ] && [ -f "models/ggml-medium.bin" ]; then
    echo "✅ Installation successful!"
    echo "You can now use Whisper.cpp for audio transcription"
else
    echo "❌ Installation failed. Please check the build process."
    exit 1
fi