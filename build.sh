#!/bin/bash

# Build script for lookout-watch agent and server
# Usage: ./build.sh [agent|server|all] [flags...]

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
VERSION="${VERSION:-dev}"
COMMIT=$(git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_DATE=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
BUILD_DIR="${BUILD_DIR:-./bin}"

# Build flags
LDFLAGS="-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}"

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# Function to build agent
build_agent() {
    print_info "Building agent..."
    
    OUTPUT="${BUILD_DIR}/agent"
    if [ "$GOOS" != "" ] || [ "$GOARCH" != "" ]; then
        OUTPUT="${BUILD_DIR}/agent-${GOOS}-${GOARCH}"
        if [ "$GOOS" = "windows" ]; then
            OUTPUT="${OUTPUT}.exe"
        fi
    fi
    
    BUILD_CMD="CGO_ENABLED=0 go build -ldflags \"${LDFLAGS}\" ${RACE_FLAG} ${TAGS_FLAG} ${DEBUG_FLAG} -o \"${OUTPUT}\" ./cmd/agent"
    if eval "${BUILD_CMD}"; then
        print_info "Agent built successfully: ${OUTPUT}"
        ls -lh "${OUTPUT}"
    else
        print_error "Failed to build agent"
        exit 1
    fi
}

# Function to build server
build_server() {
    print_info "Building server..."
    
    OUTPUT="${BUILD_DIR}/server"
    if [ "$GOOS" != "" ] || [ "$GOARCH" != "" ]; then
        OUTPUT="${BUILD_DIR}/server-${GOOS}-${GOARCH}"
        if [ "$GOOS" = "windows" ]; then
            OUTPUT="${OUTPUT}.exe"
        fi
    fi
    
    BUILD_CMD="CGO_ENABLED=0 go build -ldflags \"${LDFLAGS}\" ${RACE_FLAG} ${TAGS_FLAG} ${DEBUG_FLAG} -o \"${OUTPUT}\" ./cmd/server"
    if eval "${BUILD_CMD}"; then
        print_info "Server built successfully: ${OUTPUT}"
        ls -lh "${OUTPUT}"
    else
        print_error "Failed to build server"
        exit 1
    fi
}

# Parse arguments
TARGET="${1:-all}"
shift || true

# Parse additional flags
RACE_FLAG=""
TAGS_FLAG=""
DEBUG_FLAG=""
while [[ $# -gt 0 ]]; do
    case $1 in
        --version=*)
            VERSION="${1#*=}"
            LDFLAGS="-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}"
            shift
            ;;
        --commit=*)
            COMMIT="${1#*=}"
            LDFLAGS="-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}"
            shift
            ;;
        --build-date=*)
            BUILD_DATE="${1#*=}"
            LDFLAGS="-X main.Version=${VERSION} -X main.Commit=${COMMIT} -X main.BuildDate=${BUILD_DATE}"
            shift
            ;;
        --os=*)
            export GOOS="${1#*=}"
            shift
            ;;
        --arch=*)
            export GOARCH="${1#*=}"
            shift
            ;;
        --build-dir=*)
            BUILD_DIR="${1#*=}"
            shift
            ;;
        --race)
            RACE_FLAG="-race"
            shift
            ;;
        --tags=*)
            TAGS_FLAG="-tags ${1#*=}"
            shift
            ;;
        --debug)
            DEBUG_FLAG="-gcflags='-N -l'"
            shift
            ;;
        *)
            print_warning "Unknown flag: $1"
            shift
            ;;
    esac
done

# Create build directory
mkdir -p "${BUILD_DIR}"

# Build based on target
case "$TARGET" in
    agent)
        build_agent
        ;;
    server)
        build_server
        ;;
    all)
        build_agent
        build_server
        ;;
    *)
        print_error "Unknown target: $TARGET"
        print_info "Usage: $0 [agent|server|all] [flags...]"
        print_info ""
        print_info "Flags:"
        print_info "  --version=VERSION     Set version (default: dev)"
        print_info "  --commit=COMMIT       Set commit hash (default: git rev-parse)"
        print_info "  --build-date=DATE     Set build date (default: current date)"
        print_info "  --os=OS               Set target OS (linux, windows, darwin, etc.)"
        print_info "  --arch=ARCH           Set target architecture (amd64, arm64, etc.)"
        print_info "  --build-dir=DIR       Set output directory (default: ./bin)"
        print_info "  --race                Enable race detector"
        print_info "  --tags=TAGS           Build tags"
        print_info "  --debug               Build with debug symbols"
        exit 1
        ;;
esac

print_info "Build completed successfully!"

