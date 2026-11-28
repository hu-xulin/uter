/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
import { getModelCategory } from './model-categories'

export type ModelCategoryPath = {
  readonly primary: string
  readonly secondary?: string
}

export type ModelSectionGroup = ModelCategoryPath & {
  readonly models: string[]
}

type SectionKey = readonly [string, string?]

// Order follows the "本页导读" navigation on the official Alibaba Cloud
// model pricing page, so the picker matches the upstream documentation.
const SECTION_ORDER: readonly SectionKey[] = [
  ['文本生成-千问', '千问Max'],
  ['文本生成-千问', '千问Plus'],
  ['文本生成-千问', '千问Flash'],
  ['文本生成-千问', '千问Long'],
  ['文本生成-千问', '千问Omni'],
  ['文本生成-千问', '千问Omni-Realtime'],
  ['文本生成-千问', '千问VL'],
  ['文本生成-千问', '千问OCR'],
  ['文本生成-千问', '千问Coder'],
  ['文本生成-千问', 'Qwen-MT-Uni'],
  ['文本生成-千问', '千问翻译模型'],
  ['文本生成-千问', '千问数据挖掘模型'],
  ['文本生成-千问', '千问深入研究模型'],
  ['文本生成-千问', '通义晓蜜对话分析模型'],
  ['文本生成-千问-开源版', 'Qwen3.8'],
  ['文本生成-千问-开源版', 'Qwen3.6'],
  ['文本生成-千问-开源版', 'Qwen3.5'],
  ['文本生成-第三方模型', 'DeepSeek'],
  ['文本生成-第三方模型', 'Kimi'],
  ['文本生成-第三方模型', 'GLM'],
  ['文本生成-第三方模型', 'MiniMax'],
  ['图像生成', '千问图像生成与编辑'],
  ['图像生成', '千问图像翻译'],
  ['图像生成', 'Z-Image'],
  ['图像生成', '万相文生图'],
  ['图像生成', '万相图像生成与编辑'],
  ['图像生成', '万相通用图像编辑'],
  ['图像生成', '万相涂鸦作画'],
  ['图像生成', '万相图像局部重绘'],
  ['图像生成', '人像风格重绘'],
  ['图像生成', '人物实例分割'],
  ['图像生成', '图像擦除补全'],
  ['图像生成', '虚拟模特'],
  ['图像生成', '鞋靴模特'],
  ['图像生成', '创意海报生成'],
  ['语音识别', 'Qwen-Audio-ASR'],
  ['语音识别', 'Qwen-Audio-ASR-Streaming'],
  ['语音识别', 'Qwen-Audio-ASR-Filetrans'],
  ['语音识别', 'Qwen-Audio-ASR-Message'],
  ['语音识别', '千问ASR'],
  ['语音识别', '千问ASR-Realtime'],
  ['语音识别', 'Fun-ASR'],
  ['语音识别', 'Paraformer'],
  ['语音合成', 'Qwen-Audio-TTS'],
  ['语音合成', 'CosyVoice'],
  ['语音合成', 'Qwen-TTS'],
  ['语音合成', 'Qwen-TTS-Realtime'],
  ['语音合成', 'Sambert'],
  ['音频打标', 'Qwen-Audio-Captioner'],
  ['音频生成', 'Qwen-Audio-TTS-Next'],
  ['语音对话', 'Qwen-Audio-Realtime'],
  ['语音对话', 'Qwen-Audio-Live'],
  ['音视频翻译', '千问-LiveTranslate-Flash-Realtime'],
  ['音视频翻译', '千问-LiveTranslate-Flash'],
  ['音色复刻/设计', 'Qwen-TTS声音复刻'],
  ['视频生成', 'HappyHorse-文生视频'],
  ['视频生成', 'HappyHorse-图生视频-基于首帧'],
  ['视频生成', 'HappyHorse-参考生视频'],
  ['视频生成', 'HappyHorse-视频编辑'],
  ['视频生成', '万相3.0-视频生成'],
  ['视频生成', '万相-文生视频'],
  ['视频生成', '万相-图生视频'],
  ['视频生成', '万相-图生视频-基于首帧'],
  ['视频生成', '万相-图生视频-基于首尾帧'],
  ['视频生成', '万相-参考生视频'],
  ['视频生成', '万相-视频编辑'],
  ['视频生成', '万相-数字人'],
  ['视频生成', '万相-图生动作'],
  ['视频生成', '万相-视频换人'],
  ['视频生成', '声动人像VideoRetalk'],
  ['视频生成', '视频风格重绘'],
  ['世界模型', 'HappyOyster-世界探索（Adventure）'],
  ['排序模型', '文本排序模型'],
  ['行业模型', '意图理解'],
  ['行业模型', '角色扮演'],
  ['行业模型', '界面交互'],
  ['行业模型', '决策模型'],
  ['多模态向量'],
  ['文本向量'],
  ['多模态向量', '多模态向量'],
]

// Exact model IDs extracted from the official pricing page sections.
// Keys are lowercase so lookup works with normalized model names.
const MODEL_SECTIONS: Readonly<Record<string, SectionKey>> = {
  'qwen-max': ['文本生成-千问', '千问Max'],
  'qwen3.7-max': ['文本生成-千问', '千问Max'],
  'qwen3.7-max-2026-05-17': ['文本生成-千问', '千问Max'],
  'qwen3.7-max-2026-05-20': ['文本生成-千问', '千问Max'],
  'qwen3.7-max-2026-06-08': ['文本生成-千问', '千问Max'],
  'qwen3.7-max-preview': ['文本生成-千问', '千问Max'],
  'qwen3.8-max': ['文本生成-千问', '千问Max'],
  'qwen3.8-max-0902': ['文本生成-千问', '千问Max'],
  'qwen4-max': ['文本生成-千问', '千问Max'],
  'qwen-plus': ['文本生成-千问', '千问Plus'],
  'qwen-plus-2025-01-25': ['文本生成-千问', '千问Plus'],
  'qwen-plus-2025-04-28': ['文本生成-千问', '千问Plus'],
  'qwen-plus-2025-07-14': ['文本生成-千问', '千问Plus'],
  'qwen-plus-2025-12-01': ['文本生成-千问', '千问Plus'],
  'qwen-plus-latest': ['文本生成-千问', '千问Plus'],
  'qwen3.5-plus': ['文本生成-千问', '千问Plus'],
  'qwen3.5-plus-2026-02-15': ['文本生成-千问', '千问Plus'],
  'qwen3.5-plus-2026-04-20': ['文本生成-千问', '千问Plus'],
  'qwen3.6-plus': ['文本生成-千问', '千问Plus'],
  'qwen3.6-plus-2026-04-02': ['文本生成-千问', '千问Plus'],
  'qwen3.7-plus': ['文本生成-千问', '千问Plus'],
  'qwen3.7-plus-2026-05-26': ['文本生成-千问', '千问Plus'],
  'qwen-flash': ['文本生成-千问', '千问Flash'],
  'qwen-flash-2025-07-28': ['文本生成-千问', '千问Flash'],
  'qwen3.5-flash': ['文本生成-千问', '千问Flash'],
  'qwen3.5-flash-2026-02-23': ['文本生成-千问', '千问Flash'],
  'qwen3.6-flash': ['文本生成-千问', '千问Flash'],
  'qwen3.6-flash-2026-04-16': ['文本生成-千问', '千问Flash'],
  'qwen3.7-flash': ['文本生成-千问', '千问Flash'],
  'qwen3.7-flash-2026-07-15': ['文本生成-千问', '千问Flash'],
  'qwen3.8-flash': ['文本生成-千问', '千问Flash'],
  'qwen-long': ['文本生成-千问', '千问Long'],
  'qwen3-omni-flash': ['文本生成-千问', '千问Omni'],
  'qwen3.5-omni-flash': ['文本生成-千问', '千问Omni'],
  'qwen3.5-omni-flash-2026-03-15': ['文本生成-千问', '千问Omni'],
  'qwen3.5-omni-plus': ['文本生成-千问', '千问Omni'],
  'qwen3.5-omni-plus-2026-03-15': ['文本生成-千问', '千问Omni'],
  'qwen3.8-omni-flash': ['文本生成-千问', '千问Omni'],
  'qwen3-omni-flash-realtime-2025-09-15': [
    '文本生成-千问',
    '千问Omni-Realtime',
  ],
  'qwen3.5-omni-flash-realtime': ['文本生成-千问', '千问Omni-Realtime'],
  'qwen3.5-omni-flash-realtime-2026-03-15': [
    '文本生成-千问',
    '千问Omni-Realtime',
  ],
  'qwen3.5-omni-plus-realtime': ['文本生成-千问', '千问Omni-Realtime'],
  'qwen3.5-omni-plus-realtime-2026-03-15': [
    '文本生成-千问',
    '千问Omni-Realtime',
  ],
  'qwen3.8-omni-flash-realtime': ['文本生成-千问', '千问Omni-Realtime'],
  'qwen3-vl-plus': ['文本生成-千问', '千问VL'],
  'qwen-vl-ocr': ['文本生成-千问', '千问OCR'],
  'qwen-vl-ocr-2025-11-20': ['文本生成-千问', '千问OCR'],
  'qwen3.5-ocr': ['文本生成-千问', '千问OCR'],
  'qwen3-coder-flash': ['文本生成-千问', '千问Coder'],
  'qwen3-coder-flash-2025-07-28': ['文本生成-千问', '千问Coder'],
  'qwen-mt-uni': ['文本生成-千问', 'Qwen-MT-Uni'],
  'qwen-mt-flash': ['文本生成-千问', '千问翻译模型'],
  'qwen-mt-lite': ['文本生成-千问', '千问翻译模型'],
  'qwen-mt-plus': ['文本生成-千问', '千问翻译模型'],
  'qwen-doc-turbo': ['文本生成-千问', '千问数据挖掘模型'],
  'qwen-deep-research': ['文本生成-千问', '千问深入研究模型'],
  'qwen-deep-research-2025-12-15': ['文本生成-千问', '千问深入研究模型'],
  'tongyi-xiaomi-analysis-flash': ['文本生成-千问', '通义晓蜜对话分析模型'],
  'tongyi-xiaomi-analysis-pro': ['文本生成-千问', '通义晓蜜对话分析模型'],
  'qwen3.8-2.4t-a95b': ['文本生成-千问-开源版', 'Qwen3.8'],
  'qwen3.8-27b': ['文本生成-千问-开源版', 'Qwen3.8'],
  'qwen3.6-27b': ['文本生成-千问-开源版', 'Qwen3.6'],
  'qwen3.6-35b-a3b': ['文本生成-千问-开源版', 'Qwen3.6'],
  'qwen3.5-122b-a10b': ['文本生成-千问-开源版', 'Qwen3.5'],
  'qwen3.5-27b': ['文本生成-千问-开源版', 'Qwen3.5'],
  'qwen3.5-35b-a3b': ['文本生成-千问-开源版', 'Qwen3.5'],
  'qwen3.5-397b-a17b': ['文本生成-千问-开源版', 'Qwen3.5'],
  'deepseek-r1-distill-qwen-1.5b': ['文本生成-第三方模型', 'DeepSeek'],
  'deepseek-v4-flash-0731': ['文本生成-第三方模型', 'DeepSeek'],
  'deepseek-v4-pro': ['文本生成-第三方模型', 'DeepSeek'],
  'deepseek-v4-pro-0813': ['文本生成-第三方模型', 'DeepSeek'],
  'deepseek-v4.1-flash': ['文本生成-第三方模型', 'DeepSeek'],
  'deepseek-v4.1-flash-1017': ['文本生成-第三方模型', 'DeepSeek'],
  'kimi-k2.5': ['文本生成-第三方模型', 'Kimi'],
  'kimi-k2.6': ['文本生成-第三方模型', 'Kimi'],
  'kimi-k2.7-code': ['文本生成-第三方模型', 'Kimi'],
  'kimi-k3': ['文本生成-第三方模型', 'Kimi'],
  'kimi-k3.1-pro': ['文本生成-第三方模型', 'Kimi'],
  'kimi-k3.1-pro-prime': ['文本生成-第三方模型', 'Kimi'],
  'glm-5': ['文本生成-第三方模型', 'GLM'],
  'glm-5.1': ['文本生成-第三方模型', 'GLM'],
  'glm-5.2': ['文本生成-第三方模型', 'GLM'],
  'glm-5.2-fast-preview': ['文本生成-第三方模型', 'GLM'],
  'glm-5.3': ['文本生成-第三方模型', 'GLM'],
  'glm-5.3-prime': ['文本生成-第三方模型', 'GLM'],
  'minimax-m2.5': ['文本生成-第三方模型', 'MiniMax'],
  'qwen-image-2.0': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.0-2026-03-03': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.0-pro': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.0-pro-2026-03-03': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.0-pro-2026-04-22': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.0-pro-2026-06-22': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.1-pro': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-2.1-turbo': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-3.0': ['图像生成', '千问图像生成与编辑'],
  'qwen-image-3.0-pro': ['图像生成', '千问图像生成与编辑'],
  'qwen-mt-image': ['图像生成', '千问图像翻译'],
  'qwen-mt-image-2.0': ['图像生成', '千问图像翻译'],
  'z-image-turbo': ['图像生成', 'Z-Image'],
  'wan2.2-t2i-flash': ['图像生成', '万相文生图'],
  'wan2.2-t2i-plus': ['图像生成', '万相文生图'],
  'wan2.5-t2i-preview': ['图像生成', '万相文生图'],
  'wan2.6-t2i': ['图像生成', '万相文生图'],
  'wanx-v1': ['图像生成', '万相文生图'],
  'wanx2.0-t2i-turbo': ['图像生成', '万相文生图'],
  'wanx2.1-t2i-plus': ['图像生成', '万相文生图'],
  'wanx2.1-t2i-turbo': ['图像生成', '万相文生图'],
  'wan2.6-image': ['图像生成', '万相图像生成与编辑'],
  'wan2.7-image': ['图像生成', '万相图像生成与编辑'],
  'wan2.7-image-pro': ['图像生成', '万相图像生成与编辑'],
  'wan2.5-i2i-preview': ['图像生成', '万相通用图像编辑'],
  'wanx2.1-imageedit': ['图像生成', '万相通用图像编辑'],
  'wanx-sketch-to-image-lite': ['图像生成', '万相涂鸦作画'],
  'wanx-x-painting': ['图像生成', '万相图像局部重绘'],
  'wanx-style-repaint-v1': ['图像生成', '人像风格重绘'],
  'image-instance-segmentation': ['图像生成', '人物实例分割'],
  'image-erase-completion': ['图像生成', '图像擦除补全'],
  'virtualmodel-v2': ['图像生成', '虚拟模特'],
  'wanx-virtualmodel': ['图像生成', '虚拟模特'],
  'shoemodel-v1': ['图像生成', '鞋靴模特'],
  'wanx-poster-generation-v1': ['图像生成', '创意海报生成'],
  'qwen-audio-3.0-asr-flash': ['语音识别', 'Qwen-Audio-ASR'],
  'qwen-audio-3.1-asr-flash': ['语音识别', 'Qwen-Audio-ASR'],
  'speech-biasing': ['语音识别', 'Qwen-Audio-ASR'],
  'qwen-audio-3.0-asr-flash-streaming': [
    '语音识别',
    'Qwen-Audio-ASR-Streaming',
  ],
  'qwen-audio-3.1-asr-flash-streaming': [
    '语音识别',
    'Qwen-Audio-ASR-Streaming',
  ],
  'qwen-audio-3.0-asr-flash-filetrans': [
    '语音识别',
    'Qwen-Audio-ASR-Filetrans',
  ],
  'qwen-audio-3.1-asr-flash-filetrans': [
    '语音识别',
    'Qwen-Audio-ASR-Filetrans',
  ],
  'qwen-audio-3.1-asr-flash-message': ['语音识别', 'Qwen-Audio-ASR-Message'],
  'qwen3-asr-flash': ['语音识别', '千问ASR'],
  'qwen3-asr-flash-filetrans': ['语音识别', '千问ASR'],
  'qwen3-asr-flash-realtime': ['语音识别', '千问ASR-Realtime'],
  'fun-asr': ['语音识别', 'Fun-ASR'],
  'fun-asr-flash-2026-06-15': ['语音识别', 'Fun-ASR'],
  'fun-asr-flash-8k-realtime': ['语音识别', 'Fun-ASR'],
  'fun-asr-flash-8k-realtime-2026-01-28': ['语音识别', 'Fun-ASR'],
  'fun-asr-realtime': ['语音识别', 'Fun-ASR'],
  'fun-asr-realtime-2026-02-28': ['语音识别', 'Fun-ASR'],
  'paraformer-8k-v2': ['语音识别', 'Paraformer'],
  'paraformer-realtime-8k-v2': ['语音识别', 'Paraformer'],
  'paraformer-realtime-v2': ['语音识别', 'Paraformer'],
  'paraformer-v2': ['语音识别', 'Paraformer'],
  'qwen-audio-3.0-tts-flash': ['语音合成', 'Qwen-Audio-TTS'],
  'qwen-audio-3.0-tts-plus': ['语音合成', 'Qwen-Audio-TTS'],
  'qwen-audio-3.1-tts-flash': ['语音合成', 'Qwen-Audio-TTS'],
  'qwen-audio-3.1-tts-plus': ['语音合成', 'Qwen-Audio-TTS'],
  'cosyvoice-v2': ['语音合成', 'CosyVoice'],
  'cosyvoice-v3-flash': ['语音合成', 'CosyVoice'],
  'cosyvoice-v3-plus': ['语音合成', 'CosyVoice'],
  'cosyvoice-v3.5-flash': ['语音合成', 'CosyVoice'],
  'cosyvoice-v3.5-plus': ['语音合成', 'CosyVoice'],
  'qwen3-tts-flash': ['语音合成', 'Qwen-TTS'],
  'qwen3-tts-flash-realtime': ['语音合成', 'Qwen-TTS-Realtime'],
  'sambert-beth-v1': ['语音合成', 'Sambert'],
  'sambert-betty-v1': ['语音合成', 'Sambert'],
  'sambert-brian-v1': ['语音合成', 'Sambert'],
  'sambert-cally-v1': ['语音合成', 'Sambert'],
  'sambert-camila-v1': ['语音合成', 'Sambert'],
  'sambert-cindy-v1': ['语音合成', 'Sambert'],
  'sambert-clara-v1': ['语音合成', 'Sambert'],
  'sambert-donna-v1': ['语音合成', 'Sambert'],
  'sambert-eva-v1': ['语音合成', 'Sambert'],
  'sambert-hanna-v1': ['语音合成', 'Sambert'],
  'sambert-indah-v1': ['语音合成', 'Sambert'],
  'sambert-perla-v1': ['语音合成', 'Sambert'],
  'sambert-waan-v1': ['语音合成', 'Sambert'],
  'sambert-zhichu-v1': ['语音合成', 'Sambert'],
  'sambert-zhida-v1': ['语音合成', 'Sambert'],
  'sambert-zhide-v1': ['语音合成', 'Sambert'],
  'sambert-zhifei-v1': ['语音合成', 'Sambert'],
  'sambert-zhigui-v1': ['语音合成', 'Sambert'],
  'sambert-zhihao-v1': ['语音合成', 'Sambert'],
  'sambert-zhijia-v1': ['语音合成', 'Sambert'],
  'sambert-zhijing-v1': ['语音合成', 'Sambert'],
  'sambert-zhilun-v1': ['语音合成', 'Sambert'],
  'sambert-zhimao-v1': ['语音合成', 'Sambert'],
  'sambert-zhimiao-emo-v1': ['语音合成', 'Sambert'],
  'sambert-zhiming-v1': ['语音合成', 'Sambert'],
  'sambert-zhimo-v1': ['语音合成', 'Sambert'],
  'sambert-zhina-v1': ['语音合成', 'Sambert'],
  'sambert-zhinan-v1': ['语音合成', 'Sambert'],
  'sambert-zhiqi-v1': ['语音合成', 'Sambert'],
  'sambert-zhiqian-v1': ['语音合成', 'Sambert'],
  'sambert-zhiru-v1': ['语音合成', 'Sambert'],
  'sambert-zhishu-v1': ['语音合成', 'Sambert'],
  'sambert-zhishuo-v1': ['语音合成', 'Sambert'],
  'sambert-zhistella-v1': ['语音合成', 'Sambert'],
  'sambert-zhiting-v1': ['语音合成', 'Sambert'],
  'sambert-zhiwei-v1': ['语音合成', 'Sambert'],
  'sambert-zhixiang-v1': ['语音合成', 'Sambert'],
  'sambert-zhixiao-v1': ['语音合成', 'Sambert'],
  'sambert-zhiya-v1': ['语音合成', 'Sambert'],
  'sambert-zhiye-v1': ['语音合成', 'Sambert'],
  'sambert-zhiying-v1': ['语音合成', 'Sambert'],
  'sambert-zhiyuan-v1': ['语音合成', 'Sambert'],
  'sambert-zhiyue-v1': ['语音合成', 'Sambert'],
  'qwen-audio-3.1-captioner': ['音频打标', 'Qwen-Audio-Captioner'],
  'qwen-audio-3.1-tts-next': ['音频生成', 'Qwen-Audio-TTS-Next'],
  'qwen-audio-3.0-realtime-flash': ['语音对话', 'Qwen-Audio-Realtime'],
  'qwen-audio-3.0-realtime-plus': ['语音对话', 'Qwen-Audio-Realtime'],
  'qwen-audio-3.1-realtime-flash': ['语音对话', 'Qwen-Audio-Realtime'],
  'qwen-audio-3.1-realtime-plus': ['语音对话', 'Qwen-Audio-Realtime'],
  'qwen-audio-3.1-live': ['语音对话', 'Qwen-Audio-Live'],
  'qwen3.5-livetranslate-flash-realtime': [
    '音视频翻译',
    '千问-LiveTranslate-Flash-Realtime',
  ],
  'qwen3.5-livetranslate-flash-realtime-2026-05-19': [
    '音视频翻译',
    '千问-LiveTranslate-Flash-Realtime',
  ],
  'qwen3.8-livetranslate-flash-realtime': [
    '音视频翻译',
    '千问-LiveTranslate-Flash-Realtime',
  ],
  'qwen3-livetranslate-flash': ['音视频翻译', '千问-LiveTranslate-Flash'],
  'qwen3-livetranslate-flash-2025-12-01': [
    '音视频翻译',
    '千问-LiveTranslate-Flash',
  ],
  'qwen-voice-enrollment': ['音色复刻/设计', 'Qwen-TTS声音复刻'],
  'voice-enrollment': ['音色复刻/设计', 'Qwen-TTS声音复刻'],
  'happyhorse-1.0-t2v': ['视频生成', 'HappyHorse-文生视频'],
  'happyhorse-1.1-t2v': ['视频生成', 'HappyHorse-文生视频'],
  'happyhorse-1.0-i2v': ['视频生成', 'HappyHorse-图生视频-基于首帧'],
  'happyhorse-1.1-i2v': ['视频生成', 'HappyHorse-图生视频-基于首帧'],
  'happyhorse-1.0-r2v': ['视频生成', 'HappyHorse-参考生视频'],
  'happyhorse-1.1-r2v': ['视频生成', 'HappyHorse-参考生视频'],
  'happyhorse-1.0-video-edit': ['视频生成', 'HappyHorse-视频编辑'],
  'wan3.0-video': ['视频生成', '万相3.0-视频生成'],
  'wan3.0-video-prime': ['视频生成', '万相3.0-视频生成'],
  'wan2.2-t2v-plus': ['视频生成', '万相-文生视频'],
  'wan2.5-t2v-preview': ['视频生成', '万相-文生视频'],
  'wan2.6-t2v': ['视频生成', '万相-文生视频'],
  'wan2.7-t2v': ['视频生成', '万相-文生视频'],
  'wan2.7-t2v-2026-04-25': ['视频生成', '万相-文生视频'],
  'wan2.7-t2v-2026-06-12': ['视频生成', '万相-文生视频'],
  'wanx2.1-t2v-plus': ['视频生成', '万相-文生视频'],
  'wanx2.1-t2v-turbo': ['视频生成', '万相-文生视频'],
  'wan2.7-i2v': ['视频生成', '万相-图生视频'],
  'wan2.7-i2v-2026-04-25': ['视频生成', '万相-图生视频'],
  'wan2.2-i2v-flash': ['视频生成', '万相-图生视频-基于首帧'],
  'wan2.2-i2v-plus': ['视频生成', '万相-图生视频-基于首帧'],
  'wan2.5-i2v-preview': ['视频生成', '万相-图生视频-基于首帧'],
  'wan2.6-i2v': ['视频生成', '万相-图生视频-基于首帧'],
  'wan2.6-i2v-flash': ['视频生成', '万相-图生视频-基于首帧'],
  'wanx2.1-i2v-plus': ['视频生成', '万相-图生视频-基于首帧'],
  'wanx2.1-i2v-turbo': ['视频生成', '万相-图生视频-基于首帧'],
  'wan2.2-kf2v-flash': ['视频生成', '万相-图生视频-基于首尾帧'],
  'wanx2.1-kf2v-plus': ['视频生成', '万相-图生视频-基于首尾帧'],
  'wan2.6-r2v': ['视频生成', '万相-参考生视频'],
  'wan2.6-r2v-flash': ['视频生成', '万相-参考生视频'],
  'wan2.7-r2v': ['视频生成', '万相-参考生视频'],
  'wan2.7-r2v-2026-06-12': ['视频生成', '万相-参考生视频'],
  'wan2.7-videoedit': ['视频生成', '万相-视频编辑'],
  'wanx2.1-vace-plus': ['视频生成', '万相-视频编辑'],
  'wan2.2-s2v': ['视频生成', '万相-数字人'],
  'wan2.2-s2v-detect': ['视频生成', '万相-数字人'],
  'wan2.2-animate-move': ['视频生成', '万相-图生动作'],
  'wan2.2-animate-mix': ['视频生成', '万相-视频换人'],
  videoretalk: ['视频生成', '声动人像VideoRetalk'],
  'video-style-transform': ['视频生成', '视频风格重绘'],
  'happyoyster-1.0-adventure': [
    '世界模型',
    'HappyOyster-世界探索（Adventure）',
  ],
  'gte-rerank-v2': ['排序模型', '文本排序模型'],
  'qwen3-rerank': ['排序模型', '文本排序模型'],
  'qwen3-vl-rerank': ['排序模型', '文本排序模型'],
  'qwen3.7-text-rerank': ['排序模型', '文本排序模型'],
  'tongyi-intent-detect-v3': ['行业模型', '意图理解'],
  'qwen-flash-character': ['行业模型', '角色扮演'],
  'qwen-flash-character-2026-02-26': ['行业模型', '角色扮演'],
  'qwen-plus-character': ['行业模型', '角色扮演'],
  'gui-plus': ['行业模型', '界面交互'],
  'gui-plus-2026-02-26': ['行业模型', '界面交互'],
  'decision-model': ['行业模型', '决策模型'],
  'decision-model-preview': ['行业模型', '决策模型'],
  'multimodal-embedding-v1': ['多模态向量'],
  'qwen2.5-vl-embedding': ['多模态向量'],
  'qwen3-vl-embedding': ['多模态向量'],
  'tongyi-embedding-vision-flash': ['多模态向量'],
  'tongyi-embedding-vision-plus': ['多模态向量'],
  'qwen3.7-text-embedding': ['文本向量'],
  'qwen3.7-text-embedding-flash': ['文本向量'],
  'text-embedding-async-v1': ['文本向量'],
  'text-embedding-async-v2': ['文本向量'],
  'text-embedding-v1': ['文本向量'],
  'text-embedding-v2': ['文本向量'],
  'text-embedding-v3': ['文本向量'],
  'text-embedding-v4': ['文本向量'],
  'tongyi-embedding-vision-flash-2026-03-06': ['多模态向量', '多模态向量'],
  'tongyi-embedding-vision-plus-2026-03-06': ['多模态向量', '多模态向量'],
}

export function getModelCategoryPath(
  modelName: string,
  provider?: string
): ModelCategoryPath {
  const section = MODEL_SECTIONS[modelName.trim().toLowerCase()]
  if (section) return { primary: section[0], secondary: section[1] }
  return { primary: getModelCategory(modelName, provider) }
}

export function categorizeModelsBySection(
  models: readonly string[],
  providerByModel?: Record<string, string>
): ModelSectionGroup[] {
  const providers: Record<string, string> = {}
  if (providerByModel) {
    for (const [name, provider] of Object.entries(providerByModel)) {
      providers[name.trim().toLowerCase()] = provider
    }
  }
  const grouped = new Map<string, ModelSectionGroup>()
  for (const model of models) {
    const key = model.trim().toLowerCase()
    const path = getModelCategoryPath(model, providers[key])
    const groupKey = `${path.primary}\u0000${path.secondary ?? ''}`
    let group = grouped.get(groupKey)
    if (!group) {
      group = { ...path, models: [] }
      grouped.set(groupKey, group)
    }
    group.models.push(model)
  }
  const orderIndex = new Map(
    SECTION_ORDER.map(([primary, secondary], index) => [
      `${primary}\u0000${secondary ?? ''}`,
      index,
    ])
  )
  return [...grouped.values()].sort((a, b) => {
    const aKey = `${a.primary}\u0000${a.secondary ?? ''}`
    const bKey = `${b.primary}\u0000${b.secondary ?? ''}`
    if (a.primary === 'Other') return 1
    if (b.primary === 'Other') return -1
    const aIndex = orderIndex.get(aKey) ?? Number.MAX_SAFE_INTEGER
    const bIndex = orderIndex.get(bKey) ?? Number.MAX_SAFE_INTEGER
    if (aIndex !== bIndex) return aIndex - bIndex
    return a.primary.localeCompare(b.primary, undefined, {
      sensitivity: 'base',
    })
  })
}
