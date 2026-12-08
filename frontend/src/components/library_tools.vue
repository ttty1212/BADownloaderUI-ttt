<template>
    <FramePage title="音乐库工具">
        <var-paper ripple style="background-color: var(--color-primary-container); margin-bottom: 10px;">
            <h3 style="margin-top: 0;">音乐目录</h3>
            <var-space align="center">
                <var-input style="width: 520px;" variant="outlined" size="small" placeholder="选择要处理的音乐目录" v-model="directory" />
                <var-button type="primary" @click="chooseDirectory">选择目录</var-button>
            </var-space>
        </var-paper>

        <var-paper ripple style="background-color: var(--color-primary-container); margin-bottom: 10px;">
            <h3 style="margin-top: 0;">生成 M3U</h3>
            <p style="margin-top: 0; color: var(--color-on-surface-variant);">
                扫描目录第一层音频文件，按文件名开头的序数排序，生成 playlist_目录名.m3u。
            </p>
            <var-button type="primary" :loading="m3uLoading" @click="generateM3U">生成 M3U</var-button>
            <div v-if="m3uResult" style="margin-top: 12px;">
                <var-chip type="success">写入 {{ m3uResult.success }} 首</var-chip>
                <var-chip type="warning" v-if="m3uResult.skipped">跳过 {{ m3uResult.skipped }} 个</var-chip>
                <div style="margin-top: 8px; word-break: break-all;">{{ m3uResult.path }}</div>
                <div v-for="(warning, index) in m3uResult.warnings" :key="index" style="margin-top: 4px; color: var(--color-warning);">
                    {{ warning }}
                </div>
            </div>
        </var-paper>

        <var-paper ripple style="background-color: var(--color-primary-container); margin-bottom: 10px;">
            <h3 style="margin-top: 0;">清理重复标题</h3>
            <p style="margin-top: 0; color: var(--color-on-surface-variant);">
                当歌曲标题与分集标题相同或互相包含时，清空分集标题并保留文件名模板。
            </p>
            <var-space>
                <var-button type="primary" :loading="previewLoading" @click="previewDuplicates">预览</var-button>
                <var-button type="warning" :loading="applyLoading" :disabled="previews.length === 0" @click="applyDuplicates">执行重命名</var-button>
            </var-space>

            <div v-if="previews.length > 0" style="margin-top: 12px;">
                <var-cell v-for="(preview, index) in previews" :key="index" style="padding-left: 0; padding-right: 0;">
                    <div style="word-break: break-all;">
                        <div>{{ preview.old_name }}</div>
                        <div style="color: var(--color-primary);">→ {{ preview.new_name }}</div>
                        <div style="font-size: 12px; color: var(--color-on-surface-variant);">
                            {{ preview.reason }}
                            <var-chip type="warning" size="small" v-if="preview.target_exists">目标已存在，将跳过</var-chip>
                        </div>
                    </div>
                </var-cell>
            </div>
            <div v-else-if="previewed" style="margin-top: 12px; color: var(--color-on-surface-variant);">
                没有需要清理的文件。
            </div>

            <div v-if="applyResult" style="margin-top: 12px;">
                <var-chip type="success">成功 {{ applyResult.success }}</var-chip>
                <var-chip type="warning" v-if="applyResult.skipped">跳过 {{ applyResult.skipped }}</var-chip>
                <var-chip type="danger" v-if="applyResult.failed">失败 {{ applyResult.failed }}</var-chip>
                <div v-for="(item, index) in applyResult.errors" :key="'e' + index" style="margin-top: 4px; color: var(--color-danger);">
                    {{ item }}
                </div>
            </div>
        </var-paper>
    </FramePage>
</template>

<script setup>
import FramePage from './modules/frame_page.vue'
import { ref } from 'vue'
import { OpenDirectoryDialog, GenerateLibraryM3U, PreviewLibraryDuplicateTitles, ApplyLibraryDuplicateFixes } from '../../wailsjs/go/main/App'
import { Snackbar } from '@varlet/ui'

const directory = ref("")
const m3uLoading = ref(false)
const previewLoading = ref(false)
const applyLoading = ref(false)
const m3uResult = ref(null)
const previews = ref([])
const previewed = ref(false)
const applyResult = ref(null)

async function chooseDirectory() {
    try {
        const path = await OpenDirectoryDialog("选择音乐目录")
        if (path) {
            directory.value = path
        }
    } catch (err) {
        Snackbar.error("选择目录失败：" + (err?.message || err))
    }
}

function ensureDirectory() {
    if (!directory.value.trim()) {
        Snackbar.warning("请先选择音乐目录")
        return false
    }
    return true
}

async function generateM3U() {
    if (!ensureDirectory()) {
        return
    }
    m3uLoading.value = true
    try {
        m3uResult.value = await GenerateLibraryM3U(directory.value)
        Snackbar.success("M3U 生成完成")
    } catch (err) {
        Snackbar.error("生成失败：" + (err?.message || err))
    } finally {
        m3uLoading.value = false
    }
}

async function previewDuplicates() {
    if (!ensureDirectory()) {
        return
    }
    previewLoading.value = true
    applyResult.value = null
    try {
        previews.value = await PreviewLibraryDuplicateTitles(directory.value)
        previewed.value = true
    } catch (err) {
        Snackbar.error("预览失败：" + (err?.message || err))
    } finally {
        previewLoading.value = false
    }
}

async function applyDuplicates() {
    if (!ensureDirectory() || previews.value.length === 0) {
        return
    }
    applyLoading.value = true
    try {
        applyResult.value = await ApplyLibraryDuplicateFixes(directory.value, previews.value)
        Snackbar.success("清理完成")
        previews.value = await PreviewLibraryDuplicateTitles(directory.value)
    } catch (err) {
        Snackbar.error("执行失败：" + (err?.message || err))
    } finally {
        applyLoading.value = false
    }
}
</script>
