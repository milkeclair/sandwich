#pragma once
#include "native/nvEncodeAPI.h"
#include <d3d11.h>

class Hardware {
  static constexpr auto format = NV_ENC_BUFFER_FORMAT_ARGB;
  HMODULE library{};
  NV_ENCODE_API_FUNCTION_LIST api{};
  NV_ENC_INITIALIZE_PARAMS init{};
  NV_ENC_CONFIG config{};
  void *session{};
  NV_ENC_REGISTERED_PTR registered{};
  NV_ENC_OUTPUT_PTR output{};
  unsigned long long index{};
  bool configure(unsigned fps, unsigned bps);
  bool bind(ID3D11Texture2D *texture);
  bool submit(NV_ENC_INPUT_PTR picture, bool key);

public:
  ~Hardware();
  bool start(ID3D11Device *device, ID3D11Texture2D *texture, unsigned fps,
             unsigned bps);
  bool update(unsigned bps);
  int encode(bool key, void **data);
  void release();
};
