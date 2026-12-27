//go:build darwin && !ios && cgo
#import <Metal/Metal.h>
#import <Foundation/Foundation.h>
#include <vpx/vpx_image.h>

@interface SandwichScale : NSObject
@property(nonatomic,strong) id<MTLComputePipelineState> pipeline;
@property(nonatomic,strong) id<MTLCommandQueue> queue;
@property(nonatomic,strong) id<MTLBuffer> source;
@property(nonatomic,strong) id<MTLBuffer> output;
@end
@implementation SandwichScale
@end

void *metalCreate(const char *kernel){
 @autoreleasepool {
    id<MTLDevice> device=MTLCreateSystemDefaultDevice();
    id<MTLLibrary> lib=[device newLibraryWithSource:[NSString stringWithUTF8String:kernel] options:nil error:NULL];
    id<MTLFunction> function=[lib newFunctionWithName:@"scale"];
    if(!function)return NULL;
    SandwichScale *state=[SandwichScale new];
    state.pipeline=[device newComputePipelineStateWithFunction:function error:NULL];
    state.queue=[device newCommandQueue];
    if(!state.pipeline||!state.queue)return NULL;
    return (__bridge_retained void*)state;
 }
}
void metalRelease(void *handle){CFRelease(handle);}

int metalConvert(void *handle, const unsigned char *pixels,unsigned width,unsigned height,vpx_image_t *image){
 @autoreleasepool{
    SandwichScale *s=(__bridge SandwichScale*)handle;
    id<MTLDevice> dev=s.queue.device;
    NSUInteger bytes=(NSUInteger)width*height*4;
    unsigned w=image->d_w,h=image->d_h;
    unsigned stride=image->stride[0],uv=image->stride[1];
    unsigned yBytes=stride*h,uvBytes=uv*((h+1)/2);
    if(s.source.length<bytes)s.source=[dev newBufferWithLength:bytes options:MTLResourceStorageModeShared];
    if(s.output.length<yBytes+2*uvBytes)s.output=[dev newBufferWithLength:yBytes+2*uvBytes options:MTLResourceStorageModeShared];
    if(!s.source||!s.output)return -1;
    memcpy(s.source.contents,pixels,bytes);
    id<MTLCommandBuffer> command=[s.queue commandBuffer];
    id<MTLComputeCommandEncoder> encoder=[command computeCommandEncoder];
    if(!encoder)return -1;
    [encoder setComputePipelineState:s.pipeline];
    [encoder setBuffer:s.source offset:0 atIndex:0];
    [encoder setBuffer:s.output offset:0 atIndex:1];
    unsigned args[]={w,h,width,height,stride,uv,yBytes,uvBytes};
    [encoder setBytes:args length:sizeof(args) atIndex:2];
    [encoder dispatchThreadgroups:MTLSizeMake((w+31)/32,(h+15)/16,1) threadsPerThreadgroup:MTLSizeMake(16,8,1)];
    [encoder endEncoding];
    [command commit];[command waitUntilCompleted];
    if(command.status!=MTLCommandBufferStatusCompleted)return -1;
    const unsigned char *data=s.output.contents;
    memcpy(image->planes[0],data,yBytes);
    memcpy(image->planes[1],data+yBytes,uvBytes);
    memcpy(image->planes[2],data+yBytes+uvBytes,uvBytes);
    return 0;
 }
}
