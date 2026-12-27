#pragma once
#include <d3d11.h>
#include <wrl/client.h>

struct Processor {
  Microsoft::WRL::ComPtr<ID3D11VideoDevice> video;
  Microsoft::WRL::ComPtr<ID3D11VideoContext> context;
  Microsoft::WRL::ComPtr<ID3D11VideoProcessorEnumerator> formats;
  Microsoft::WRL::ComPtr<ID3D11VideoProcessor> processor;
  Microsoft::WRL::ComPtr<ID3D11Texture2D> input, output;
  Microsoft::WRL::ComPtr<ID3D11VideoProcessorInputView> src;
  Microsoft::WRL::ComPtr<ID3D11VideoProcessorOutputView> dst;

  bool init(ID3D11Device *device, ID3D11DeviceContext *ctx, UINT w, UINT h,
            D3D11_TEXTURE2D_DESC tex) {
    D3D11_VIDEO_PROCESSOR_CONTENT_DESC spec{};
    spec.InputFrameFormat = D3D11_VIDEO_FRAME_FORMAT_PROGRESSIVE;
    spec.InputFrameRate = spec.OutputFrameRate = {60, 1};
    spec.InputWidth = w;
    spec.InputHeight = h;
    spec.OutputWidth = tex.Width;
    spec.OutputHeight = tex.Height;
    spec.Usage = D3D11_VIDEO_USAGE_OPTIMAL_SPEED;
    if (FAILED(device->QueryInterface(IID_PPV_ARGS(&video))) ||
        FAILED(ctx->QueryInterface(IID_PPV_ARGS(&context))) ||
        FAILED(video->CreateVideoProcessorEnumerator(&spec, &formats)) ||
        FAILED(video->CreateVideoProcessor(formats.Get(), 0, &processor)))
      return false;
    tex.Usage = D3D11_USAGE_DEFAULT;
    tex.CPUAccessFlags = 0;
    tex.BindFlags = D3D11_BIND_RENDER_TARGET;
    if (FAILED(device->CreateTexture2D(&tex, nullptr, &output)))
      return false;
    tex.Width = w;
    tex.Height = h;
    tex.BindFlags = 0;
    if (FAILED(device->CreateTexture2D(&tex, nullptr, &input)))
      return false;
    D3D11_VIDEO_PROCESSOR_INPUT_VIEW_DESC from{};
    from.ViewDimension = D3D11_VPIV_DIMENSION_TEXTURE2D;
    D3D11_VIDEO_PROCESSOR_OUTPUT_VIEW_DESC to{};
    to.ViewDimension = D3D11_VPOV_DIMENSION_TEXTURE2D;
    if (FAILED(video->CreateVideoProcessorInputView(input.Get(), formats.Get(),
                                                    &from, &src)) ||
        FAILED(video->CreateVideoProcessorOutputView(output.Get(),
                                                     formats.Get(), &to, &dst)))
      return false;
    context->VideoProcessorSetStreamAutoProcessingMode(processor.Get(), 0,
                                                       FALSE);
    context->VideoProcessorSetStreamFrameFormat(processor.Get(), 0,
                                                spec.InputFrameFormat);
    return true;
  }

  bool copy(ID3D11DeviceContext *ctx, ID3D11Texture2D *frame,
            ID3D11Texture2D *stage) {
    D3D11_TEXTURE2D_DESC actual{}, expected{};
    frame->GetDesc(&actual);
    (input ? input.Get() : stage)->GetDesc(&expected);
    if (actual.Width != expected.Width || actual.Height != expected.Height ||
        actual.Format != expected.Format)
      return false;
    if (!processor) {
      ctx->CopyResource(stage, frame);
      return true;
    }
    ctx->CopyResource(input.Get(), frame);
    D3D11_VIDEO_PROCESSOR_STREAM stream{};
    stream.Enable = TRUE;
    stream.pInputSurface = src.Get();
    if (FAILED(context->VideoProcessorBlt(processor.Get(), dst.Get(), 0, 1,
                                          &stream)))
      return false;
    ctx->CopyResource(stage, output.Get());
    return true;
  }
};
