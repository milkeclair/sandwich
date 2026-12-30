//go:build linux && !android && cgo

#include "native/nvEncodeAPI.h"
#include <cstdlib>
#include <cstring>
#include <dlfcn.h>
#include <new>

class Hardware {
  static constexpr auto format = NV_ENC_BUFFER_FORMAT_ABGR;
  void *cuda{}, *library{}, *session{};
  int device{};
  void *context{};
  int (*drop)(int){};
  NV_ENCODE_API_FUNCTION_LIST api{};
  NV_ENC_INITIALIZE_PARAMS init{};
  NV_ENC_CONFIG config{};
  NV_ENC_INPUT_PTR input{};
  NV_ENC_OUTPUT_PTR output{};
  unsigned long long index{};
  bool configure(unsigned fps, unsigned bps);
  bool submit(NV_ENC_INPUT_PTR picture, bool key);
  bool update(unsigned bps);

public:
  ~Hardware();
  bool start(int w, int h, int fps, int bps);
  int encode(const unsigned char *pixels, int stride, int bps, bool key, void **data);
  void release() { api.nvEncUnlockBitstream(session, output); }
};

#include "nvenc_common.inc"

Hardware::~Hardware() {
  if (session) {
    if (output) api.nvEncDestroyBitstreamBuffer(session, output);
    if (input) api.nvEncDestroyInputBuffer(session, input);
    api.nvEncDestroyEncoder(session);
  }
  if (context) drop(device);
  if (library) dlclose(library);
  if (cuda) dlclose(cuda);
}

bool Hardware::start(int w, int h, int fps, int bps) {
  cuda = dlopen("libcuda.so.1", RTLD_NOW | RTLD_LOCAL);
  library = dlopen("libnvidia-encode.so.1", RTLD_NOW | RTLD_LOCAL);
  if (!cuda || !library) return false;
  auto load = reinterpret_cast<int (*)(unsigned)>(dlsym(cuda, "cuInit"));
  auto get = reinterpret_cast<int (*)(int *,int)>(dlsym(cuda, "cuDeviceGet"));
  auto retain = reinterpret_cast<int (*)(void **,int)>(dlsym(cuda, "cuDevicePrimaryCtxRetain"));
  drop = reinterpret_cast<int (*)(int)>(dlsym(cuda, "cuDevicePrimaryCtxRelease_v2"));
  auto create = reinterpret_cast<decltype(&NvEncodeAPICreateInstance)>(
      dlsym(library, "NvEncodeAPICreateInstance"));
  if (!load || !get || !retain || !drop || !create || load(0) ||
      get(&device, 0) || retain(&context, device)) return false;
  api.version = NV_ENCODE_API_FUNCTION_LIST_VER;
  if (create(&api) != NV_ENC_SUCCESS) return false;
  NV_ENC_OPEN_ENCODE_SESSION_EX_PARAMS open{};
  open.version = NV_ENC_OPEN_ENCODE_SESSION_EX_PARAMS_VER;
  open.deviceType = NV_ENC_DEVICE_TYPE_CUDA;
  open.device = context;
  open.apiVersion = NVENCAPI_VERSION;
  if (api.nvEncOpenEncodeSessionEx(&open, &session) != NV_ENC_SUCCESS) return false;
  init.encodeWidth = init.darWidth = w;
  init.encodeHeight = init.darHeight = h;
  if (!configure(fps, bps)) return false;
  NV_ENC_CREATE_INPUT_BUFFER in{};
  in.version = NV_ENC_CREATE_INPUT_BUFFER_VER;
  in.width = w;
  in.height = h;
  in.bufferFmt = format;
  if (api.nvEncCreateInputBuffer(session, &in) != NV_ENC_SUCCESS) return false;
  input = in.inputBuffer;
  NV_ENC_CREATE_BITSTREAM_BUFFER out{};
  out.version = NV_ENC_CREATE_BITSTREAM_BUFFER_VER;
  if (api.nvEncCreateBitstreamBuffer(session, &out) != NV_ENC_SUCCESS) return false;
  output = out.bitstreamBuffer;
  return true;
}

int Hardware::encode(const unsigned char *pixels, int stride, int bps, bool key, void **data) {
  if (!update(bps)) return -1;
  NV_ENC_LOCK_INPUT_BUFFER in{};
  in.version = NV_ENC_LOCK_INPUT_BUFFER_VER;
  in.inputBuffer = input;
  if (api.nvEncLockInputBuffer(session, &in) != NV_ENC_SUCCESS) return -1;
  const auto row = init.encodeWidth * 4;
  bool valid = in.bufferDataPtr && in.pitch >= row && stride >= int(row);
  if (valid) {
    auto dst = static_cast<unsigned char *>(in.bufferDataPtr);
    for (unsigned y = 0; y < init.encodeHeight; ++y)
      std::memcpy(dst + y * in.pitch, pixels + y * size_t(stride), row);
  }
  if (api.nvEncUnlockInputBuffer(session, input) != NV_ENC_SUCCESS || !valid ||
      !submit(input, key)) return -1;
  NV_ENC_LOCK_BITSTREAM lock{};
  lock.version = NV_ENC_LOCK_BITSTREAM_VER;
  lock.outputBitstream = output;
  if (api.nvEncLockBitstream(session, &lock) != NV_ENC_SUCCESS) return -1;
  if (!lock.bitstreamBufferPtr || !lock.bitstreamSizeInBytes ||
      lock.bitstreamSizeInBytes > (1u << 24)) {
    release();
    return -1;
  }
  *data = lock.bitstreamBufferPtr;
  return int(lock.bitstreamSizeInBytes);
}

extern "C" void closeEncoder(void *p) {
  if (!p) return;
  static_cast<Hardware *>(p)->~Hardware();
  std::free(p);
}

extern "C" void *openEncoder(int w, int h, int fps, int bps) {
  // Linux 版の配布物で C++ ランタイムを必須にしない。
  void *storage = std::malloc(sizeof(Hardware));
  if (!storage) return nullptr;
  auto encoder = new (storage) Hardware();
  if (encoder->start(w, h, fps, bps)) return encoder;
  closeEncoder(storage);
  return nullptr;
}
extern "C" int compressFrame(void *p, const unsigned char *src, int stride,
                             int bps, int key, void **data) {
  return static_cast<Hardware *>(p)->encode(src, stride, bps, key != 0, data);
}
extern "C" void unlockFrame(void *p) { static_cast<Hardware *>(p)->release(); }
