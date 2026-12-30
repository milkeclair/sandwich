bool Hardware::configure(unsigned fps, unsigned bps) {
  init.version = NV_ENC_INITIALIZE_PARAMS_VER;
  init.encodeGUID = NV_ENC_CODEC_AV1_GUID;
  init.presetGUID = NV_ENC_PRESET_P3_GUID;
  init.tuningInfo = NV_ENC_TUNING_INFO_ULTRA_LOW_LATENCY;
  init.frameRateNum = fps;
  init.frameRateDen = 1;
  init.enablePTD = 1;
  NV_ENC_PRESET_CONFIG preset{};
  preset.version = NV_ENC_PRESET_CONFIG_VER;
  preset.presetCfg.version = NV_ENC_CONFIG_VER;
  if (api.nvEncGetEncodePresetConfigEx(session, init.encodeGUID,
                                       init.presetGUID, init.tuningInfo,
                                       &preset) != NV_ENC_SUCCESS)
    return false;
  config = preset.presetCfg;
  config.profileGUID = NV_ENC_AV1_PROFILE_MAIN_GUID;
  // 定期キーフレームの送出待ちで画面が止まるため、開始時と復旧要求時に明示的に送る。
  config.gopLength = NVENC_INFINITE_GOPLENGTH;
  config.frameIntervalP = 1;
  config.rcParams.rateControlMode = NV_ENC_PARAMS_RC_CBR;
  config.rcParams.averageBitRate = bps;
  config.rcParams.enableLookahead = 0;
  config.rcParams.zeroReorderDelay = 1;
  auto &av1 = config.encodeCodecConfig.av1Config;
  av1.idrPeriod = config.gopLength;
  av1.repeatSeqHdr = 1;
  av1.outputAnnexBFormat = 0;
  av1.chromaFormatIDC = 1;
  init.encodeConfig = &config;
  return api.nvEncInitializeEncoder(session, &init) == NV_ENC_SUCCESS;
}
bool Hardware::update(unsigned bps) {
  if (config.rcParams.averageBitRate == bps)
    return true;
  NV_ENC_RECONFIGURE_PARAMS params{};
  params.version = NV_ENC_RECONFIGURE_PARAMS_VER;
  params.reInitEncodeParams = init;
  config.rcParams.averageBitRate = bps;
  return api.nvEncReconfigureEncoder(session, &params) == NV_ENC_SUCCESS;
}
bool Hardware::submit(NV_ENC_INPUT_PTR picture, bool key) {
  NV_ENC_PIC_PARAMS p{};
  p.version = NV_ENC_PIC_PARAMS_VER;
  p.inputWidth = init.encodeWidth;
  p.inputHeight = init.encodeHeight;
  p.inputBuffer = picture;
  p.outputBitstream = output;
  p.inputTimeStamp = index++;
  p.bufferFmt = format;
  p.pictureStruct = NV_ENC_PIC_STRUCT_FRAME;
  if (key)
    p.encodePicFlags = NV_ENC_PIC_FLAG_FORCEIDR | NV_ENC_PIC_FLAG_OUTPUT_SPSPPS;
  return api.nvEncEncodePicture(session, &p) == NV_ENC_SUCCESS;
}
