//go:build windows && amd64 && cgo

#include "nvenc.h"
#include "processor.h"
#include <d3d11.h>
#include <dxgi1_2.h>
#include <memory>
#include <wrl/client.h>

using Microsoft::WRL::ComPtr;

struct Desktop {
  ComPtr<ID3D11Device> device;
  ComPtr<ID3D11DeviceContext> context;
  ComPtr<IDXGIOutputDuplication> duplication;
  ComPtr<ID3D11Texture2D> staging;
  Processor scale;
  DXGI_MODE_ROTATION rotation;
  UINT width, height, fps;
  Hardware encoder;
};

extern "C" void closeScreen(Desktop *s) { delete s; }

static bool create(Desktop &s, IDXGIAdapter1 *adapter, IDXGIOutput *output,
                   UINT w, UINT h) {
  ComPtr<IDXGIOutput1> source;
  if (FAILED(output->QueryInterface(IID_PPV_ARGS(&source))) ||
      FAILED(D3D11CreateDevice(adapter, D3D_DRIVER_TYPE_UNKNOWN, nullptr,
                               D3D11_CREATE_DEVICE_BGRA_SUPPORT, nullptr, 0,
                               D3D11_SDK_VERSION, &s.device, nullptr,
                               &s.context)) ||
      FAILED(source->DuplicateOutput(s.device.Get(), &s.duplication)))
    return false;
  DXGI_OUTDUPL_DESC desc{};
  s.duplication->GetDesc(&desc);
  s.rotation = desc.Rotation;
  if (s.rotation == DXGI_MODE_ROTATION_ROTATE90 ||
      s.rotation == DXGI_MODE_ROTATION_ROTATE270) {
    std::swap(w, h);
    std::swap(s.width, s.height);
  }
  D3D11_TEXTURE2D_DESC tex{};
  tex.Width = s.width;
  tex.Height = s.height;
  tex.Format = DXGI_FORMAT_B8G8R8A8_UNORM;
  tex.MipLevels = tex.ArraySize = tex.SampleDesc.Count = 1;
  tex.Usage = s.fps ? D3D11_USAGE_DEFAULT : D3D11_USAGE_STAGING;
  tex.CPUAccessFlags = s.fps ? 0 : D3D11_CPU_ACCESS_READ;
  if (FAILED(s.device->CreateTexture2D(&tex, nullptr, &s.staging)))
    return false;
  if (s.fps &&
      (s.rotation != DXGI_MODE_ROTATION_IDENTITY ||
       !s.encoder.start(s.device.Get(), s.staging.Get(), s.fps, 4000000)))
    return false;
  return (w == s.width && h == s.height) ||
         s.scale.init(s.device.Get(), s.context.Get(), w, h, tex);
}

extern "C" Desktop *openScreen(unsigned id, int x, int y, int w, int h,
                               int width, int height, unsigned fps) {
  ComPtr<IDXGIFactory1> factory;
  if (FAILED(CreateDXGIFactory1(IID_PPV_ARGS(&factory))))
    return nullptr;
  for (UINT i = 0;; i++) {
    ComPtr<IDXGIAdapter1> adapter;
    if (FAILED(factory->EnumAdapters1(i, &adapter)))
      return nullptr;
    for (UINT j = 0;; j++) {
      ComPtr<IDXGIOutput> output;
      if (FAILED(adapter->EnumOutputs(j, &output)))
        break;
      DXGI_OUTPUT_DESC desc{};
      if (FAILED(output->GetDesc(&desc)) || !desc.AttachedToDesktop ||
          static_cast<unsigned>(reinterpret_cast<uintptr_t>(desc.Monitor)) !=
              id)
        continue;
      RECT r = desc.DesktopCoordinates;
      if (r.left != x || r.top != y || r.right - x != w || r.bottom - y != h)
        return nullptr;
      std::unique_ptr<Desktop> s(new (std::nothrow) Desktop{});
      if (!s)
        return nullptr;
      s->fps = fps;
      s->width = width;
      s->height = height;
      if (!create(*s, adapter.Get(), output.Get(), w, h))
        return nullptr;
      return s.release();
    }
  }
}

static void copyRows(Desktop &s, D3D11_MAPPED_SUBRESOURCE mapped,
                     uint32_t *dst) {
  UINT w = s.width, h = s.height;
  for (UINT y = 0; y < h; y++) {
    auto row = reinterpret_cast<const uint32_t *>(
        static_cast<const BYTE *>(mapped.pData) + y * mapped.RowPitch);
    switch (s.rotation) {
    case DXGI_MODE_ROTATION_ROTATE90:
      for (UINT x = 0; x < w; x++)
        dst[x * h + h - 1 - y] = row[x];
      break;
    case DXGI_MODE_ROTATION_ROTATE180:
      for (UINT x = 0; x < w; x++)
        dst[(h - 1 - y) * w + w - 1 - x] = row[x];
      break;
    case DXGI_MODE_ROTATION_ROTATE270:
      for (UINT x = 0; x < w; x++)
        dst[(w - 1 - x) * h + y] = row[x];
      break;
    default:
      memcpy(dst + y * w, row, w * 4);
    }
  }
}

extern "C" int readScreen(Desktop *s, void *pixels, unsigned timeout) {
  DXGI_OUTDUPL_FRAME_INFO info{};
  ComPtr<IDXGIResource> resource;
  HRESULT result = s->duplication->AcquireNextFrame(timeout, &info, &resource);
  if (result == DXGI_ERROR_WAIT_TIMEOUT)
    return 0;
  if (FAILED(result))
    return -1;
  ComPtr<ID3D11Texture2D> texture;
  bool ok = SUCCEEDED(resource.As(&texture)) &&
            s->scale.copy(s->context.Get(), texture.Get(), s->staging.Get());
  if (FAILED(s->duplication->ReleaseFrame()) || !ok)
    return -1;
  if (s->fps)
    return 1;
  D3D11_MAPPED_SUBRESOURCE mapped{};
  if (FAILED(s->context->Map(s->staging.Get(), 0, D3D11_MAP_READ, 0, &mapped)))
    return -1;
  copyRows(*s, mapped, static_cast<uint32_t *>(pixels));
  s->context->Unmap(s->staging.Get(), 0);
  return 1;
}

extern "C" int encodeScreen(Desktop *s, unsigned bps, int force, void **data) {
  if (!s->fps || !s->encoder.update(bps))
    return -1;
  return s->encoder.encode(force != 0, data);
}
extern "C" void releaseScreen(Desktop *s) { s->encoder.release(); }
