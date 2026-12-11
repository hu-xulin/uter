/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero AGPL as published by the Free Software
Foundation, either version 3 of the License, or (at your option) any later
version.
*/

package model

import "strings"

// seedanceBuiltinDescriptions 是渠道私有短名视频模型的内置确定性描述。
//
// 背景：定价页把这批 seedance 短名作为独立模型展示（分组 vd-seedance /
// vd-seedance-ab，供应商字节跳动），但它们是渠道侧别名，官方目录
// （basellm / models.dev）与上游 llm-metadata 三语目录都不认识这些短名，
// 于是自动元数据填充与描述同步全部跳过，卡片长期显示「暂无描述。」。
//
// 内部文档 ai-model-videos-seedance.mdx 只能给出整条 Seedance 系列的通用
// 描述，无法区分 2.0 / 2.5 / fast / mini / ab 变体，且子串匹配会把
// seedance-2.0-mini 误判到 Gemini 音频文档。这里按真实模型名给出一一对应
// 的确定性描述，作为补全链路最可靠的兜底，不依赖任何外部请求或 LLM。
//
// 描述只陈述模型名与能力本身可证实的事实（视频生成、文生/图生/视频续写），
// 不编造分辨率、时长或价格数字——那属于渠道真值，由计费链路单独提供。
// 七个语种与 ModelDescriptionLocales 一致，避免任何界面回退到英文原文。
var seedanceBuiltinDescriptions = map[string]LocalizedDescription{
	"seedance-2.0": {
		"zh":    "字节跳动 Seedance 2.0 标准版视频生成模型，支持文生视频、图生视频与视频续写/编辑。",
		"zh-TW": "字節跳動 Seedance 2.0 標準版影片生成模型，支援文生影片、圖生影片與影片續寫/編輯。",
		"en":    "ByteDance Seedance 2.0 standard video generation model, supporting text-to-video, image-to-video, and video continuation/editing.",
		"fr":    "Modèle de génération vidéo standard ByteDance Seedance 2.0, prenant en charge la génération de vidéos à partir de texte ou d'image, ainsi que la continuation et l'édition de vidéos.",
		"ru":    "Стандартная модель генерации видео ByteDance Seedance 2.0: генерация видео по тексту, по изображению, а также продолжение и редактирование видео.",
		"ja":    "ByteDance Seedance 2.0 標準版の動画生成モデル。テキストから動画、画像から動画、動画の続き・編集に対応します。",
		"vi":    "Mô hình tạo video chuẩn ByteDance Seedance 2.0, hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video.",
	},
	"seedance-2.0-fast": {
		"zh":    "字节跳动 Seedance 2.0 快速版视频生成模型，支持文生视频、图生视频与视频续写/编辑，生成延迟更低。",
		"zh-TW": "字節跳動 Seedance 2.0 快速版影片生成模型，支援文生影片、圖生影片與影片續寫/編輯，生成延遲更低。",
		"en":    "ByteDance Seedance 2.0 fast video generation model, supporting text-to-video, image-to-video, and video continuation/editing with lower latency.",
		"fr":    "Modèle de génération vidéo rapide ByteDance Seedance 2.0, prenant en charge la génération de vidéos à partir de texte ou d'image et la continuation/édition, avec une latence réduite.",
		"ru":    "Быстрая модель генерации видео ByteDance Seedance 2.0: генерация по тексту и изображению, продолжение и редактирование с меньшей задержкой.",
		"ja":    "ByteDance Seedance 2.0 高速版の動画生成モデル。テキストから動画、画像から動画、動画の続き・編集に対応し、生成が高速です。",
		"vi":    "Mô hình tạo video phiên bản nhanh ByteDance Seedance 2.0, hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video với độ trễ thấp hơn.",
	},
	"seedance-2.0-mini": {
		"zh":    "字节跳动 Seedance 2.0 轻量版视频生成模型，支持文生视频、图生视频与视频续写/编辑，适合成本敏感的视频生成场景。",
		"zh-TW": "字節跳動 Seedance 2.0 輕量版影片生成模型，支援文生影片、圖生影片與影片續寫/編輯，適合成本敏感的影片生成場景。",
		"en":    "ByteDance Seedance 2.0 mini lightweight video generation model, supporting text-to-video, image-to-video, and video continuation/editing for cost-sensitive use cases.",
		"fr":    "Modèle de génération vidéo léger ByteDance Seedance 2.0, prenant en charge la génération de vidéos à partir de texte ou d'image et la continuation/édition, adapté aux usages sensibles au coût.",
		"ru":    "Облегчённая модель генерации видео ByteDance Seedance 2.0: генерация по тексту и изображению, продолжение и редактирование; подходит для задач с ограниченным бюджетом.",
		"ja":    "ByteDance Seedance 2.0 軽量版の動画生成モデル。テキストから動画、画像から動画、動画の続き・編集に対応し、コスト重視の用途に適しています。",
		"vi":    "Mô hình tạo video phiên bản nhẹ ByteDance Seedance 2.0, hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video, phù hợp cho các trường hợp nhạy về chi phí.",
	},
	"seedance-2.5": {
		"zh":    "字节跳动 Seedance 2.5 视频生成模型，支持文生视频、图生视频与视频续写/编辑，是 2.x 系列的升级版本。",
		"zh-TW": "字節跳動 Seedance 2.5 影片生成模型，支援文生影片、圖生影片與影片續寫/編輯，是 2.x 系列的升級版本。",
		"en":    "ByteDance Seedance 2.5 video generation model, supporting text-to-video, image-to-video, and video continuation/editing; an upgraded release in the 2.x series.",
		"fr":    "Modèle de génération vidéo ByteDance Seedance 2.5, prenant en charge la génération de vidéos à partir de texte ou d'image et la continuation/édition; une version améliorée de la série 2.x.",
		"ru":    "Модель генерации видео ByteDance Seedance 2.5: генерация по тексту и изображению, продолжение и редактирование; обновлённая версия серии 2.x.",
		"ja":    "ByteDance Seedance 2.5 の動画生成モデル。テキストから動画、画像から動画、動画の続き・編集に対応する 2.x シリーズのアップグレード版です。",
		"vi":    "Mô hình tạo video ByteDance Seedance 2.5, hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video; là phiên bản nâng cấp của dòng 2.x.",
	},
	"seedance-2.0-ab": {
		"zh":    "字节跳动 Seedance 2.0 视频生成模型（AB 分组变体），支持文生视频、图生视频与视频续写/编辑。",
		"zh-TW": "字節跳動 Seedance 2.0 影片生成模型（AB 分組變體），支援文生影片、圖生影片與影片續寫/編輯。",
		"en":    "ByteDance Seedance 2.0 video generation model (AB group variant), supporting text-to-video, image-to-video, and video continuation/editing.",
		"fr":    "Modèle de génération vidéo ByteDance Seedance 2.0 (variante du groupe AB), prenant en charge la génération de vidéos à partir de texte ou d'image et la continuation/édition.",
		"ru":    "Модель генерации видео ByteDance Seedance 2.0 (вариант группы AB): генерация по тексту и изображению, продолжение и редактирование видео.",
		"ja":    "ByteDance Seedance 2.0 動画生成モデル（AB グループ版）。テキストから動画、画像から動画、動画の続き・編集に対応します。",
		"vi":    "Mô hình tạo video ByteDance Seedance 2.0 (biến thể nhóm AB), hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video.",
	},
	"seedance-2.5-ab": {
		"zh":    "字节跳动 Seedance 2.5 视频生成模型（AB 分组变体），支持文生视频、图生视频与视频续写/编辑。",
		"zh-TW": "字節跳動 Seedance 2.5 影片生成模型（AB 分組變體），支援文生影片、圖生影片與影片續寫/編輯。",
		"en":    "ByteDance Seedance 2.5 video generation model (AB group variant), supporting text-to-video, image-to-video, and video continuation/editing.",
		"fr":    "Modèle de génération vidéo ByteDance Seedance 2.5 (variante du groupe AB), prenant en charge la génération de vidéos à partir de texte ou d'image et la continuation/édition.",
		"ru":    "Модель генерации видео ByteDance Seedance 2.5 (вариант группы AB): генерация по тексту и изображению, продолжение и редактирование видео.",
		"ja":    "ByteDance Seedance 2.5 動画生成モデル（AB グループ版）。テキストから動画、画像から動画、動画の続き・編集に対応します。",
		"vi":    "Mô hình tạo video ByteDance Seedance 2.5 (biến thể nhóm AB), hỗ trợ tạo video từ văn bản, từ hình ảnh và tiếp nối/chỉnh sửa video.",
	},
}

// BuiltinDescriptionForModel 返回模型名对应的内置多语描述副本。
//
// 返回拷贝而非共享 map：调用方（补全链路、迁移）会往结果里补写其他语种，
// 直接返回内部 map 会让一次调用污染全局表，导致后续模型拿到不属于它的文本。
// 未命中返回 nil。
func BuiltinDescriptionForModel(modelName string) LocalizedDescription {
	builtin, ok := seedanceBuiltinDescriptions[strings.TrimSpace(modelName)]
	if !ok || len(builtin) == 0 {
		return nil
	}
	out := make(LocalizedDescription, len(builtin))
	for locale, text := range builtin {
		out[locale] = text
	}
	return out
}

// HasBuiltinDescription 报告模型名是否有内置描述。
func HasBuiltinDescription(modelName string) bool {
	_, ok := seedanceBuiltinDescriptions[strings.TrimSpace(modelName)]
	return ok
}
