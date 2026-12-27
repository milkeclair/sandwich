#include <metal_stdlib>
using namespace metal;
kernel void scale(device const uchar4 *src [[buffer(0)]],
                  device uchar *dst [[buffer(1)]],constant uint *args [[buffer(2)]],
                  uint2 id [[thread_position_in_grid]]) {
    uint2 size=uint2(args[0],args[1]),inputSize=uint2(args[2],args[3]);
    if(any(id*2>=size))return;
    float3 mean=0;
    uint stride=inputSize.x;
    for(uint i=0;i<4;i++){
        uint2 p=min(id*2+uint2(i%2,i/2),size-1);
        float2 pos=(float2(p)+0.5f)*float2(inputSize)/float2(size)-0.5f;
        uint2 a=uint2(pos),b=min(a+1,inputSize-1);
        float3 top=mix(float3(src[a.y*stride+a.x].xyz),float3(src[a.y*stride+b.x].xyz),fract(pos.x));
        float3 bottom=mix(float3(src[b.y*stride+a.x].xyz),float3(src[b.y*stride+b.x].xyz),fract(pos.x));
        float3 rgb=mix(top,bottom,fract(pos.y));
        mean+=rgb*0.25f;
        dst[p.y*args[4]+p.x]=uchar(round(16+dot(rgb,float3(66,129,25)/256)));
    }
    uint index=args[6]+id.y*args[5]+id.x;
    dst[index]=uchar(round(128+dot(mean,float3(-38,-74,112)/256)));
    dst[index+args[7]]=uchar(round(128+dot(mean,float3(112,-94,-18)/256)));
}
