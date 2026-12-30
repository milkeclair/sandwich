//go:build windows && amd64 && cgo

#include "nvenc.h"

Hardware::~Hardware() {
  if (session) {
    if (output)
      api.nvEncDestroyBitstreamBuffer(session, output);
    if (registered)
      api.nvEncUnregisterResource(session, registered);
    api.nvEncDestroyEncoder(session);
  }
  if (library)
    FreeLibrary(library);
}
bool Hardware::start(ID3D11Device *device, ID3D11Texture2D *texture,
                     unsigned fps, unsigned bps) {
  library = LoadLibraryExW(L"nvEncodeAPI64.dll", nullptr,
                           LOAD_LIBRARY_SEARCH_SYSTEM32);
  if (!library)
    return false;
  auto create = reinterpret_cast<decltype(&NvEncodeAPICreateInstance)>(
      GetProcAddress(library, "NvEncodeAPICreateInstance"));
  api.version = NV_ENCODE_API_FUNCTION_LIST_VER;
  if (!create || create(&api) != NV_ENC_SUCCESS)
    return false;
  NV_ENC_OPEN_ENCODE_SESSION_EX_PARAMS open{};
  open.version = NV_ENC_OPEN_ENCODE_SESSION_EX_PARAMS_VER;
  open.deviceType = NV_ENC_DEVICE_TYPE_DIRECTX;
  open.device = device;
  open.apiVersion = NVENCAPI_VERSION;
  if (api.nvEncOpenEncodeSessionEx(&open, &session) != NV_ENC_SUCCESS)
    return false;
  D3D11_TEXTURE2D_DESC desc{};
  texture->GetDesc(&desc);
  init.encodeWidth = init.darWidth = desc.Width;
  init.encodeHeight = init.darHeight = desc.Height;
  return configure(fps, bps) && bind(texture);
}
#include "nvenc_common.inc"
bool Hardware::bind(ID3D11Texture2D *texture) {
  NV_ENC_REGISTER_RESOURCE reg{};
  reg.version = NV_ENC_REGISTER_RESOURCE_VER;
  reg.resourceType = NV_ENC_INPUT_RESOURCE_TYPE_DIRECTX;
  reg.resourceToRegister = texture;
  reg.width = init.encodeWidth;
  reg.height = init.encodeHeight;
  reg.bufferFormat = NV_ENC_BUFFER_FORMAT_ARGB;
  reg.bufferUsage = NV_ENC_INPUT_IMAGE;
  if (api.nvEncRegisterResource(session, &reg) != NV_ENC_SUCCESS)
    return false;
  registered = reg.registeredResource;
  NV_ENC_CREATE_BITSTREAM_BUFFER buffer{};
  buffer.version = NV_ENC_CREATE_BITSTREAM_BUFFER_VER;
  if (api.nvEncCreateBitstreamBuffer(session, &buffer) != NV_ENC_SUCCESS)
    return false;
  output = buffer.bitstreamBuffer;
  return true;
}
int Hardware::encode(bool key, void **data) {
  NV_ENC_MAP_INPUT_RESOURCE map{};
  map.version = NV_ENC_MAP_INPUT_RESOURCE_VER;
  map.registeredResource = registered;
  if (api.nvEncMapInputResource(session, &map) != NV_ENC_SUCCESS)
    return -1;
  NV_ENC_LOCK_BITSTREAM lock{};
  lock.version = NV_ENC_LOCK_BITSTREAM_VER;
  lock.outputBitstream = output;
  bool ok = submit(map.mappedResource, key) &&
            api.nvEncLockBitstream(session, &lock) == NV_ENC_SUCCESS;
  api.nvEncUnmapInputResource(session, map.mappedResource);
  if (!ok)
    return -1;
  if (!lock.bitstreamBufferPtr || !lock.bitstreamSizeInBytes ||
      lock.bitstreamSizeInBytes > (1u << 24)) {
    release();
    return -1;
  }
  *data = lock.bitstreamBufferPtr;
  return int(lock.bitstreamSizeInBytes);
}
void Hardware::release() { api.nvEncUnlockBitstream(session, output); }
