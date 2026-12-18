//go:build darwin && cgo

#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import <CoreAudio/CoreAudioTypes.h>
#import <math.h>

API_AVAILABLE(macos(13.0))
@interface SandwichSound : NSObject <SCStreamOutput>
@property(nonatomic,strong) SCStream *stream;
@property(nonatomic,strong) NSMutableData *pcm;
@property(nonatomic) BOOL stopped;
@end

@implementation SandwichSound
- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)sample ofType:(SCStreamOutputType)type {
    if (type != SCStreamOutputTypeAudio || !CMSampleBufferDataIsReady(sample)) return;
    const AudioStreamBasicDescription *fmt = CMAudioFormatDescriptionGetStreamBasicDescription(CMSampleBufferGetFormatDescription(sample));
    if (!fmt || fmt->mFormatID != kAudioFormatLinearPCM || !(fmt->mFormatFlags & kAudioFormatFlagIsFloat)
        || fmt->mBitsPerChannel != 32 || fmt->mChannelsPerFrame != 1 || fmt->mSampleRate != 48000) return;
    CMBlockBufferRef data = CMSampleBufferGetDataBuffer(sample);
    if (!data) return;
    size_t n = CMBlockBufferGetDataLength(data)/sizeof(float);
    if (!n || n > 4096) return;
    float values[4096];
    int16_t samples[4096];
    if (CMBlockBufferCopyDataBytes(data,0,n*sizeof(float),values)) return;
    for (size_t i=0;i<n;i++) samples[i]=(int16_t)(fmaxf(-1,fminf(1,values[i]))*32767);
    @synchronized(self) {
        if (self.pcm.length + n*2 > 960*6) self.pcm.length=0;
        [self.pcm appendBytes:samples length:n*2];
    }
}
@end

void *outputOpen(void) {
    @autoreleasepool {
        if (@available(macOS 13.0,*)) {
            SandwichSound *sound = [SandwichSound new];
            sound.pcm = [NSMutableData data];
            [SCShareableContent getShareableContentExcludingDesktopWindows:YES onScreenWindowsOnly:YES completionHandler:^(SCShareableContent *content,NSError *error) {
                SCDisplay *display = content.displays.firstObject;
                if (!display) return;
                SCContentFilter *filter = [[SCContentFilter alloc] initWithDisplay:display excludingWindows:@[]];
                SCStreamConfiguration *config = [SCStreamConfiguration new];
                config.capturesAudio = YES;
                config.excludesCurrentProcessAudio = YES;
                config.sampleRate = 48000;
                config.channelCount = 1;
                config.width = config.height = 2;
                config.minimumFrameInterval = CMTimeMake(1,1);
                SCStream *stream = [[SCStream alloc] initWithFilter:filter configuration:config delegate:nil];
                @synchronized(sound) {
                    if (sound.stopped || ![stream addStreamOutput:sound type:SCStreamOutputTypeAudio sampleHandlerQueue:dispatch_queue_create("sandwich.audio",DISPATCH_QUEUE_SERIAL) error:NULL]) return;
                    sound.stream = stream;
                    [stream startCaptureWithCompletionHandler:^(NSError *failure){
                        @synchronized(sound) {
                            if (!failure && sound.stopped) [stream stopCaptureWithCompletionHandler:nil];
                        }
                    }];
                }
            }];
            return (__bridge_retained void *)sound;
        }
        return NULL;
    }
}
int outputRead(void *device,void *out) {
    if (@available(macOS 13.0,*)) {
        SandwichSound *sound = (__bridge SandwichSound *)device;
        @synchronized(sound) {
            if (sound.pcm.length < 960) return 0;
            [sound.pcm getBytes:out length:960];
            [sound.pcm replaceBytesInRange:NSMakeRange(0,960) withBytes:NULL length:0];
            return 1;
        }
    }
    return -1;
}
void outputClose(void *device) {
    @autoreleasepool {
        if (@available(macOS 13.0,*)) {
            SandwichSound *sound = (__bridge_transfer SandwichSound *)device;
            @synchronized(sound) {
                sound.stopped = YES;
                [sound.stream stopCaptureWithCompletionHandler:nil];
                sound.stream = nil;
            }
        }
    }
}
