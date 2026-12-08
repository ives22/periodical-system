<template>
    <el-card shadow="never" class="memo-panel-card">
        <template #header>
            <div class="memo-header">
                <div class="memo-header-left">
                    <span class="memo-icon-wrap">
                        <el-icon :size="16"><Notebook /></el-icon>
                    </span>
                    <span class="memo-title">个人备忘录</span>
                    <span v-if="memoList.length > 0" class="memo-count">{{ memoList.length }}</span>
                    <span v-if="activeMemo" class="save-badge" :class="saveStatus">
                        <span class="status-dot"></span>
                        <span>{{ saveStatusText }}</span>
                    </span>
                </div>

                <div class="memo-header-right">
                    <!-- 预览 / 编辑 分段切换 -->
                    <div v-if="activeMemo" class="mode-switch">
                        <button
                            type="button"
                            class="mode-btn"
                            :class="{ active: viewMode === 'preview' }"
                            @click="switchMode('preview')"
                        >
                            <el-icon :size="13"><View /></el-icon>
                            <span>预览</span>
                        </button>
                        <button
                            type="button"
                            class="mode-btn"
                            :class="{ active: viewMode === 'edit' }"
                            @click="switchMode('edit')"
                        >
                            <el-icon :size="13"><EditPen /></el-icon>
                            <span>编辑</span>
                        </button>
                    </div>

                    <el-tooltip v-if="activeMemo" content="复制内容" placement="top">
                        <button type="button" class="icon-btn" @click="handleCopyContent">
                            <el-icon :size="14"><CopyDocument /></el-icon>
                        </button>
                    </el-tooltip>

                    <el-tooltip v-if="activeMemo" content="展开分屏编辑与预览" placement="top">
                        <button type="button" class="icon-btn" @click="expandDialogVisible = true">
                            <el-icon :size="14"><FullScreen /></el-icon>
                        </button>
                    </el-tooltip>

                    <button type="button" class="new-memo-btn" :disabled="creating" @click="handleCreateMemo(false)">
                        <el-icon :size="13"><Plus /></el-icon>
                        <span>新建</span>
                    </button>
                </div>
            </div>
        </template>

        <div v-loading="loading" class="memo-container">
            <!-- 空状态引导 -->
            <div v-if="!loading && memoList.length === 0" class="memo-empty">
                <div class="empty-illustration">
                    <el-icon :size="28"><EditPen /></el-icon>
                </div>
                <h4>记录您的专属工作备忘</h4>
                <p>仅您个人可见，支持纯文本、Markdown 排版、<code>《期刊名》</code>高亮及可勾选待办清单。</p>
                <div class="empty-actions">
                    <el-button type="primary" size="small" :loading="creating" @click="handleCreateMemo(false)">
                        <el-icon><Plus /></el-icon>
                        <span>新建空白备忘录</span>
                    </el-button>
                    <el-button size="small" plain :loading="creating" @click="handleCreateMemo(true)">
                        使用示例模板
                    </el-button>
                </div>
            </div>

            <!-- 备忘录主体 -->
            <template v-else-if="activeMemo">
                <!-- 便签多条切换条 -->
                <div class="memo-tabs-bar">
                    <div class="tabs-scroll">
                        <button
                            v-for="item in memoList"
                            :key="item.id"
                            type="button"
                            class="memo-tab-pill"
                            :class="{ active: item.id === activeMemo.id, pinned: item.is_pinned === 1 }"
                            @click="handleSelectMemo(item)"
                        >
                            <span v-if="item.is_pinned === 1" class="pin-mark" title="已置顶">📌</span>
                            <span class="tab-label">{{ item.title || '未命名备忘录' }}</span>
                        </button>
                    </div>

                    <div class="active-ops">
                        <el-tooltip :content="activeMemo.is_pinned === 1 ? '取消置顶' : '置顶此备忘录'" placement="top">
                            <button
                                type="button"
                                class="mini-op-btn"
                                :class="{ active: activeMemo.is_pinned === 1 }"
                                @click="handleTogglePin"
                            >
                                <el-icon :size="13"><StarFilled v-if="activeMemo.is_pinned === 1" /><Star v-else /></el-icon>
                            </button>
                        </el-tooltip>
                        <el-tooltip content="删除此备忘录" placement="top">
                            <button type="button" class="mini-op-btn danger" @click="handleDeleteMemo">
                                <el-icon :size="13"><Delete /></el-icon>
                            </button>
                        </el-tooltip>
                    </div>
                </div>

                <!-- 预览模式 -->
                <div v-if="viewMode === 'preview'" class="memo-preview-area" @dblclick="switchMode('edit')">
                    <div class="preview-title-row">
                        <h3 class="preview-title">{{ draftTitle || '未命名备忘录' }}</h3>
                        <span class="dblclick-tip">双击正文可快速编辑</span>
                    </div>
                    <div
                        v-if="draftContent.trim()"
                        class="memo-md-content"
                        v-html="renderedPreviewHtml"
                        @click="handlePreviewClick"
                    ></div>
                    <div v-else class="preview-empty-hint" @click="switchMode('edit')">
                        暂无内容，点击此处开始记录...
                    </div>
                </div>

                <!-- 编辑模式 -->
                <div v-else ref="editAreaRef" class="memo-edit-area" @keydown="handleEditorKeydown">
                    <div class="edit-title-wrap">
                        <input
                            v-model="draftTitle"
                            type="text"
                            maxlength="120"
                            placeholder="输入备忘录标题..."
                            class="title-input"
                            @input="scheduleAutoSave"
                        />
                    </div>
                    <div class="edit-toolbar">
                        <button type="button" class="tb-btn" title="插入二级标题" @click="insertSnippet('## ', '标题')">
                            H
                        </button>
                        <button type="button" class="tb-btn" title="文字加粗" @click="insertSnippet('**', '重点内容', '**')">
                            <strong>B</strong>
                        </button>
                        <button type="button" class="tb-btn" title="插入待办清单" @click="insertLinePrefix('- [ ] ')">
                            ☑ 待办
                        </button>
                        <button type="button" class="tb-btn" title="插入无序列表" @click="insertLinePrefix('- ')">
                            • 列表
                        </button>
                        <button type="button" class="tb-btn" title="插入期刊名高亮" @click="insertSnippet('《', '期刊名', '》')">
                            《刊名》
                        </button>
                        <button type="button" class="tb-btn" title="插入当前时间" @click="insertCurrentTime">
                            🕒 时间
                        </button>
                    </div>
                    <textarea
                        ref="editorRef"
                        v-model="draftContent"
                        class="content-textarea"
                        placeholder="随手记录客户需求、选刊待办或常用话术...&#10;支持纯文本或 Markdown 语法（如 - [ ] 待办事项、**加粗**、《期刊名》高亮）"
                        @input="scheduleAutoSave"
                    ></textarea>
                </div>

                <!-- 底部状态栏 -->
                <div ref="footerRef" class="memo-footer">
                    <div class="footer-meta">
                        <span>更新于 {{ formatUpdatedTime(activeMemo.updated_at) }}</span>
                        <span class="meta-dot">·</span>
                        <span>{{ draftContent.length }} 字</span>
                    </div>
                    <div class="footer-actions">
                        <span v-if="viewMode === 'edit'" class="shortcut-hint">Ctrl+S 立即保存</span>
                        <button
                            v-if="viewMode === 'edit'"
                            type="button"
                            class="save-now-btn"
                            :disabled="saveStatus === 'saving'"
                            @click="saveCurrentMemo(true)"
                        >
                            保存
                        </button>
                    </div>
                </div>
            </template>
        </div>

        <!-- 沉浸式大屏分屏编辑/预览弹窗 -->
        <el-dialog
            v-model="expandDialogVisible"
            :title="`个人备忘录 · ${draftTitle || '未命名备忘录'}`"
            width="86%"
            top="6vh"
            class="memo-expand-dialog"
            destroy-on-close
        >
            <div v-if="activeMemo" class="split-workspace" @keydown="handleEditorKeydown">
                <!-- 左栏：编辑 -->
                <div class="split-pane split-left">
                    <div class="split-pane-header">
                        <input
                            v-model="draftTitle"
                            type="text"
                            maxlength="120"
                            placeholder="输入备忘录标题..."
                            class="split-title-input"
                            @input="scheduleAutoSave"
                        />
                        <div class="edit-toolbar compact">
                            <button type="button" class="tb-btn" @click="insertSnippet('## ', '标题', '', true)">H</button>
                            <button type="button" class="tb-btn" @click="insertSnippet('**', '重点', '**', true)">
                                <strong>B</strong>
                            </button>
                            <button type="button" class="tb-btn" @click="insertLinePrefix('- [ ] ', true)">☑ 待办</button>
                            <button type="button" class="tb-btn" @click="insertLinePrefix('- ', true)">• 列表</button>
                            <button type="button" class="tb-btn" @click="insertSnippet('《', '期刊名', '》', true)">《刊名》</button>
                            <button type="button" class="tb-btn" @click="insertCurrentTime(true)">🕒 时间</button>
                        </div>
                    </div>
                    <textarea
                        ref="expandEditorRef"
                        v-model="draftContent"
                        class="split-textarea"
                        placeholder="在此输入备忘录内容，右侧将实时同步预览..."
                        @input="scheduleAutoSave"
                    ></textarea>
                </div>

                <!-- 右栏：实时预览 -->
                <div class="split-pane split-right">
                    <div class="split-pane-header preview-hdr">
                        <span>实时预览（支持直接勾选待办）</span>
                        <span class="save-badge" :class="saveStatus">
                            <span class="status-dot"></span>
                            <span>{{ saveStatusText }}</span>
                        </span>
                    </div>
                    <div class="split-preview-scroll">
                        <h3 class="preview-title">{{ draftTitle || '未命名备忘录' }}</h3>
                        <div
                            v-if="draftContent.trim()"
                            class="memo-md-content"
                            v-html="renderedPreviewHtml"
                            @click="handlePreviewClick"
                        ></div>
                        <div v-else class="preview-empty-hint">左侧输入内容后，此处将实时渲染预览...</div>
                    </div>
                </div>
            </div>

            <template #footer>
                <div class="dialog-footer-bar">
                    <span class="footer-meta">共 {{ draftContent.length }} 字 · 支持 Ctrl+S 快捷键保存</span>
                    <div class="dialog-footer-btns">
                        <el-button size="small" @click="handleCopyContent">复制全文</el-button>
                        <el-button
                            type="primary"
                            size="small"
                            :loading="saveStatus === 'saving'"
                            @click="saveCurrentMemo(true)"
                        >
                            立即保存
                        </el-button>
                        <el-button size="small" @click="expandDialogVisible = false">关闭</el-button>
                    </div>
                </div>
            </template>
        </el-dialog>
    </el-card>
</template>

<script setup lang="ts">
import { ref, computed, nextTick, onMounted, onActivated, onDeactivated, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
    Notebook,
    View,
    EditPen,
    CopyDocument,
    FullScreen,
    Plus,
    Star,
    StarFilled,
    Delete,
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import {
    reqMemoList,
    reqCreateMemo,
    reqUpdateMemo,
    reqDeleteMemo,
    type UserMemoItem,
} from '@/api/memo'
import { renderGFMMarkdown, toggleMarkdownTask } from '@/utils/markdown'
import { copyTextToClipboard } from '@/utils/clipboard'

const loading = ref(false)
const creating = ref(false)
const memoList = ref<UserMemoItem[]>([])
const activeMemoId = ref<number | null>(null)
const viewMode = ref<'preview' | 'edit'>('preview')
const expandDialogVisible = ref(false)

const draftTitle = ref('')
const draftContent = ref('')
const saveStatus = ref<'saved' | 'dirty' | 'saving'>('saved')
const lastSavedAt = ref<number>(0)

const editAreaRef = ref<HTMLElement | null>(null)
const footerRef = ref<HTMLElement | null>(null)
const editorRef = ref<HTMLTextAreaElement | null>(null)
const expandEditorRef = ref<HTMLTextAreaElement | null>(null)
let autoSaveTimer: ReturnType<typeof setTimeout> | null = null

const activeMemo = computed<UserMemoItem | null>(() => {
    if (!activeMemoId.value) return null
    return memoList.value.find((m) => m.id === activeMemoId.value) || null
})

const renderedPreviewHtml = computed(() => renderGFMMarkdown(draftContent.value))

const saveStatusText = computed(() => {
    if (saveStatus.value === 'saving') return '保存中...'
    if (saveStatus.value === 'dirty') return '待保存'
    if (lastSavedAt.value > 0) {
        return `已保存 ${dayjs(lastSavedAt.value * 1000).format('HH:mm')}`
    }
    return '已同步'
})

const formatUpdatedTime = (ts: number) => {
    if (!ts) return '刚刚'
    return dayjs(ts * 1000).format('MM-DD HH:mm')
}

const syncDraftFromMemo = (item: UserMemoItem | null) => {
    if (!item) {
        draftTitle.value = ''
        draftContent.value = ''
        saveStatus.value = 'saved'
        lastSavedAt.value = 0
        return
    }
    draftTitle.value = item.title || ''
    draftContent.value = item.content || ''
    saveStatus.value = 'saved'
    lastSavedAt.value = item.updated_at || 0
}

const loadMemos = async (preferId?: number) => {
    loading.value = true
    try {
        const res = await reqMemoList()
        if (res.code === 200 && Array.isArray(res.data)) {
            memoList.value = res.data
            if (memoList.value.length === 0) {
                activeMemoId.value = null
                syncDraftFromMemo(null)
            } else {
                const targetId = preferId ?? activeMemoId.value
                const found = memoList.value.find((m) => m.id === targetId) || memoList.value[0]
                activeMemoId.value = found.id
                syncDraftFromMemo(found)
            }
        }
    } catch {
        // ignore
    } finally {
        loading.value = false
    }
}

const clearAutoSaveTimer = () => {
    if (autoSaveTimer) {
        clearTimeout(autoSaveTimer)
        autoSaveTimer = null
    }
}

const saveCurrentMemo = async (showToast = false) => {
    clearAutoSaveTimer()
    const current = activeMemo.value
    if (!current) return

    const nextTitle = draftTitle.value.trim() || '未命名备忘录'
    const nextContent = draftContent.value

    // 若内容与标题均未变化且非显式保存，直接标记已保存
    if (!showToast && nextTitle === current.title && nextContent === current.content) {
        saveStatus.value = 'saved'
        return
    }

    saveStatus.value = 'saving'
    try {
        const res = await reqUpdateMemo(current.id, {
            title: nextTitle,
            content: nextContent,
        })
        if (res.code === 200 && res.data) {
            current.title = res.data.title
            current.content = res.data.content
            current.updated_at = res.data.updated_at
            draftTitle.value = res.data.title
            lastSavedAt.value = res.data.updated_at
            saveStatus.value = 'saved'
            if (showToast) {
                ElMessage.success('备忘录已保存')
            }
        } else {
            saveStatus.value = 'dirty'
            if (showToast) {
                ElMessage.error(res.msg || '保存失败')
            }
        }
    } catch {
        saveStatus.value = 'dirty'
        if (showToast) {
            ElMessage.error('保存失败，请检查网络')
        }
    }
}

const scheduleAutoSave = () => {
    saveStatus.value = 'dirty'
    clearAutoSaveTimer()
    autoSaveTimer = setTimeout(() => {
        saveCurrentMemo(false)
    }, 1500)
}

const handleSelectMemo = async (item: UserMemoItem) => {
    if (activeMemo.value && activeMemo.value.id === item.id) return
    if (saveStatus.value === 'dirty') {
        await saveCurrentMemo(false)
    }
    activeMemoId.value = item.id
    syncDraftFromMemo(item)
    viewMode.value = 'preview'
}

const switchMode = async (mode: 'preview' | 'edit') => {
    if (viewMode.value === mode) return
    if (viewMode.value === 'edit' && saveStatus.value === 'dirty') {
        await saveCurrentMemo(false)
    }
    viewMode.value = mode
    if (mode === 'edit') {
        nextTick(() => {
            editorRef.value?.focus()
        })
    }
}

const handleCreateMemo = async (useTemplate: boolean) => {
    if (creating.value) return
    if (saveStatus.value === 'dirty') {
        await saveCurrentMemo(false)
    }
    creating.value = true
    try {
        const today = dayjs().format('MM/DD')
        const payload = useTemplate
            ? {
                  title: `${today} 工作待办`,
                  content: `## 今日核心跟进\n- [ ] 核对《西部学刊》最新排期与版面费\n- [ ] 回复客户：教育类知网省级、预算 2000 内、需开发票\n- [x] 整理本周低价刊物推荐清单\n\n## 临时备忘\n> 支持直接使用 **加粗**、待办勾选以及《期刊名》自动高亮。`,
              }
            : {
                  title: `${today} 备忘录`,
                  content: '',
              }

        const res = await reqCreateMemo(payload)
        if (res.code === 200 && res.data) {
            memoList.value.unshift(res.data)
            // 维持置顶项在前
            memoList.value.sort((a, b) => b.is_pinned - a.is_pinned || b.updated_at - a.updated_at)
            activeMemoId.value = res.data.id
            syncDraftFromMemo(res.data)
            viewMode.value = useTemplate ? 'preview' : 'edit'
            if (!useTemplate) {
                nextTick(() => {
                    editorRef.value?.focus()
                })
            }
            ElMessage.success('已新建备忘录')
        } else {
            ElMessage.error(res.msg || '新建失败')
        }
    } catch {
        ElMessage.error('新建备忘录失败')
    } finally {
        creating.value = false
    }
}

const handleTogglePin = async () => {
    const current = activeMemo.value
    if (!current) return
    const nextPin = current.is_pinned === 1 ? 0 : 1
    try {
        const res = await reqUpdateMemo(current.id, { is_pinned: nextPin })
        if (res.code === 200 && res.data) {
            current.is_pinned = res.data.is_pinned
            current.updated_at = res.data.updated_at
            memoList.value.sort((a, b) => b.is_pinned - a.is_pinned || b.updated_at - a.updated_at)
            ElMessage.success(nextPin === 1 ? '已置顶' : '已取消置顶')
        }
    } catch {
        ElMessage.error('操作失败')
    }
}

const handleDeleteMemo = async () => {
    const current = activeMemo.value
    if (!current) return
    try {
        await ElMessageBox.confirm(`确定删除备忘录「${current.title || '未命名备忘录'}」吗？删除后无法恢复。`, '删除确认', {
            confirmButtonText: '确定删除',
            cancelButtonText: '取消',
            type: 'warning',
        })
        clearAutoSaveTimer()
        const res = await reqDeleteMemo(current.id)
        if (res.code === 200) {
            memoList.value = memoList.value.filter((m) => m.id !== current.id)
            if (memoList.value.length > 0) {
                activeMemoId.value = memoList.value[0].id
                syncDraftFromMemo(memoList.value[0])
            } else {
                activeMemoId.value = null
                syncDraftFromMemo(null)
            }
            ElMessage.success('已删除备忘录')
        } else {
            ElMessage.error(res.msg || '删除失败')
        }
    } catch {
        // cancelled
    }
}

// 预览模式下点击待办复选框：直接切换源 Markdown 并自动保存
const handlePreviewClick = (e: MouseEvent) => {
    const target = e.target as HTMLElement | null
    if (!target) return
    if (target.classList.contains('md-task-checkbox')) {
        const idxAttr = target.getAttribute('data-task-index')
        if (idxAttr === null) return
        const taskIdx = Number(idxAttr)
        if (Number.isNaN(taskIdx)) return
        draftContent.value = toggleMarkdownTask(draftContent.value, taskIdx)
        saveCurrentMemo(false)
    }
}

const handleCopyContent = async () => {
    const text = draftContent.value.trim() || draftTitle.value.trim()
    if (!text) {
        ElMessage.warning('当前备忘录暂无内容可复制')
        return
    }
    const ok = await copyTextToClipboard(text)
    if (ok) {
        ElMessage.success('已复制备忘录内容')
    } else {
        ElMessage.error('复制失败')
    }
}

const handleEditorKeydown = (e: KeyboardEvent) => {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 's') {
        e.preventDefault()
        saveCurrentMemo(true)
    }
}

const getTargetTextarea = (inDialog = false) => (inDialog ? expandEditorRef.value : editorRef.value)

const insertSnippet = (prefix: string, placeholder: string, suffix = '', inDialog = false) => {
    const el = getTargetTextarea(inDialog)
    if (!el) {
        draftContent.value += `${prefix}${placeholder}${suffix}`
        scheduleAutoSave()
        return
    }
    const start = el.selectionStart ?? draftContent.value.length
    const end = el.selectionEnd ?? draftContent.value.length
    const selected = draftContent.value.slice(start, end) || placeholder
    const nextVal =
        draftContent.value.slice(0, start) + prefix + selected + suffix + draftContent.value.slice(end)
    draftContent.value = nextVal
    scheduleAutoSave()
    nextTick(() => {
        el.focus()
        const selStart = start + prefix.length
        el.setSelectionRange(selStart, selStart + selected.length)
    })
}

const insertLinePrefix = (prefix: string, inDialog = false) => {
    const el = getTargetTextarea(inDialog)
    if (!el) {
        const sep = draftContent.value && !draftContent.value.endsWith('\n') ? '\n' : ''
        draftContent.value += `${sep}${prefix}`
        scheduleAutoSave()
        return
    }
    const start = el.selectionStart ?? draftContent.value.length
    const before = draftContent.value.slice(0, start)
    const needNewline = before.length > 0 && !before.endsWith('\n')
    const insertText = (needNewline ? '\n' : '') + prefix
    draftContent.value = before + insertText + draftContent.value.slice(start)
    scheduleAutoSave()
    nextTick(() => {
        el.focus()
        const pos = start + insertText.length
        el.setSelectionRange(pos, pos)
    })
}

const insertCurrentTime = (inDialog = false) => {
    const stamp = dayjs().format('YYYY-MM-DD HH:mm')
    insertSnippet('', stamp, ' ', inDialog)
}

// 点击编辑框外部时，自动保存并切回预览模式
const handleDocumentMouseDown = (e: MouseEvent) => {
    if (viewMode.value !== 'edit' || expandDialogVisible.value) return
    const target = e.target as HTMLElement | null
    if (!target) return

    // 点击在编辑区域、底部保存栏、卡片右上角工具按钮，或 Element Plus 弹窗/浮层内时不退出编辑
    if (
        editAreaRef.value?.contains(target) ||
        footerRef.value?.contains(target) ||
        target.closest('.memo-header-right') ||
        target.closest('.el-overlay, .el-dialog, .el-message-box, .el-popper')
    ) {
        return
    }

    switchMode('preview')
}

// 离开页面或切回页面时，自动保存并恢复为预览模式
const resetToPreviewWithSave = () => {
    if (saveStatus.value === 'dirty') {
        saveCurrentMemo(false)
    }
    if (viewMode.value === 'edit') {
        viewMode.value = 'preview'
    }
    expandDialogVisible.value = false
}

onMounted(() => {
    loadMemos()
    document.addEventListener('mousedown', handleDocumentMouseDown, true)
})

onDeactivated(() => {
    resetToPreviewWithSave()
})

onActivated(() => {
    viewMode.value = 'preview'
})

onBeforeUnmount(() => {
    document.removeEventListener('mousedown', handleDocumentMouseDown, true)
    resetToPreviewWithSave()
    clearAutoSaveTimer()
})
</script>

<style scoped lang="scss">
.memo-panel-card {
    border-radius: 12px;
    border: 1px solid #e2e8f0;
    height: 100%;
    display: flex;
    flex-direction: column;

    :deep(.el-card__header) {
        padding: 13px 18px;
        border-bottom: 1px solid #f1f5f9;
    }

    :deep(.el-card__body) {
        padding: 0;
        flex: 1;
        display: flex;
        flex-direction: column;
        min-height: 360px;
    }
}

.memo-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;

    .memo-header-left {
        display: flex;
        align-items: center;
        gap: 8px;

        .memo-icon-wrap {
            width: 26px;
            height: 26px;
            border-radius: 7px;
            background: #eff6ff;
            color: #2563eb;
            display: inline-flex;
            align-items: center;
            justify-content: center;
        }

        .memo-title {
            font-size: 14.5px;
            font-weight: 700;
            color: #0f172a;
        }

        .memo-count {
            font-size: 11px;
            font-weight: 600;
            color: #475569;
            background: #f1f5f9;
            padding: 1px 7px;
            border-radius: 999px;
        }
    }

    .memo-header-right {
        display: flex;
        align-items: center;
        gap: 6px;
    }
}

.save-badge {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 11.5px;
    padding: 2px 8px;
    border-radius: 999px;
    background: #f0fdf4;
    color: #15803d;

    .status-dot {
        width: 6px;
        height: 6px;
        border-radius: 50%;
        background: #22c55e;
    }

    &.dirty {
        background: #fffbeb;
        color: #b45309;

        .status-dot {
            background: #f59e0b;
        }
    }

    &.saving {
        background: #eff6ff;
        color: #1d4ed8;

        .status-dot {
            background: #3b82f6;
        }
    }
}

.mode-switch {
    display: inline-flex;
    align-items: center;
    background: #f1f5f9;
    padding: 2px;
    border-radius: 7px;

    .mode-btn {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        border: none;
        background: transparent;
        color: #64748b;
        font-size: 12px;
        font-weight: 500;
        padding: 4px 10px;
        border-radius: 5px;
        cursor: pointer;
        transition: all 0.15s ease;

        &:hover {
            color: #0f172a;
        }

        &.active {
            background: #ffffff;
            color: #2563eb;
            font-weight: 600;
            box-shadow: 0 1px 3px rgba(15, 23, 42, 0.08);
        }
    }
}

.icon-btn {
    width: 28px;
    height: 28px;
    border-radius: 7px;
    border: 1px solid #e2e8f0;
    background: #ffffff;
    color: #64748b;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
        border-color: #93c5fd;
        color: #2563eb;
        background: #eff6ff;
    }
}

.new-memo-btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    height: 28px;
    padding: 0 10px;
    border-radius: 7px;
    border: none;
    background: #2563eb;
    color: #ffffff;
    font-size: 12px;
    font-weight: 500;
    cursor: pointer;
    transition: background 0.15s ease;

    &:hover {
        background: #1d4ed8;
    }

    &:disabled {
        opacity: 0.6;
        cursor: not-allowed;
    }
}

.memo-container {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 360px;
    max-height: 410px;
}

.memo-empty {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 28px 24px;
    text-align: center;

    .empty-illustration {
        width: 56px;
        height: 56px;
        border-radius: 16px;
        background: linear-gradient(135deg, #eff6ff 0%, #eef2ff 100%);
        color: #3b82f6;
        display: flex;
        align-items: center;
        justify-content: center;
        margin-bottom: 14px;
    }

    h4 {
        font-size: 15px;
        font-weight: 600;
        color: #0f172a;
        margin: 0 0 6px;
    }

    p {
        font-size: 12.5px;
        color: #64748b;
        line-height: 1.6;
        max-width: 360px;
        margin: 0 0 18px;

        code {
            background: #eff6ff;
            color: #2563eb;
            padding: 1px 5px;
            border-radius: 4px;
            font-size: 12px;
        }
    }

    .empty-actions {
        display: flex;
        align-items: center;
        gap: 10px;
    }
}

.memo-tabs-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 8px 14px;
    background: #f8fafc;
    border-bottom: 1px solid #f1f5f9;

    .tabs-scroll {
        flex: 1;
        display: flex;
        align-items: center;
        gap: 6px;
        overflow-x: auto;
        padding-bottom: 2px;

        &::-webkit-scrollbar {
            height: 4px;
        }

        &::-webkit-scrollbar-thumb {
            background: #cbd5e1;
            border-radius: 999px;
        }
    }

    .memo-tab-pill {
        display: inline-flex;
        align-items: center;
        gap: 4px;
        max-width: 150px;
        padding: 4px 10px;
        border-radius: 6px;
        border: 1px solid #e2e8f0;
        background: #ffffff;
        color: #475569;
        font-size: 12px;
        cursor: pointer;
        flex-shrink: 0;
        transition: all 0.15s ease;

        .pin-mark {
            font-size: 11px;
            line-height: 1;
        }

        .tab-label {
            overflow: hidden;
            text-overflow: ellipsis;
            white-space: nowrap;
        }

        &:hover {
            border-color: #cbd5e1;
            color: #0f172a;
        }

        &.active {
            border-color: #93c5fd;
            background: #eff6ff;
            color: #1d4ed8;
            font-weight: 600;
        }
    }

    .active-ops {
        display: flex;
        align-items: center;
        gap: 4px;
        flex-shrink: 0;
    }

    .mini-op-btn {
        width: 24px;
        height: 24px;
        border-radius: 5px;
        border: none;
        background: transparent;
        color: #94a3b8;
        display: inline-flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        transition: all 0.15s ease;

        &:hover {
            background: #e2e8f0;
            color: #334155;
        }

        &.active {
            color: #d97706;
            background: #fef3c7;
        }

        &.danger:hover {
            background: #fee2e2;
            color: #dc2626;
        }
    }
}

.memo-preview-area {
    flex: 1;
    overflow-y: auto;
    padding: 14px 18px;

    .preview-title-row {
        display: flex;
        align-items: baseline;
        justify-content: space-between;
        gap: 10px;
        margin-bottom: 10px;
        padding-bottom: 8px;
        border-bottom: 1px dashed #e2e8f0;

        .dblclick-tip {
            font-size: 11px;
            color: #94a3b8;
            flex-shrink: 0;
        }
    }
}

.preview-title {
    font-size: 15px;
    font-weight: 700;
    color: #0f172a;
    margin: 0;
    word-break: break-word;
}

.preview-empty-hint {
    font-size: 13px;
    color: #94a3b8;
    padding: 18px 0;
    cursor: pointer;
    transition: color 0.15s ease;

    &:hover {
        color: #2563eb;
    }
}

.memo-edit-area {
    flex: 1;
    display: flex;
    flex-direction: column;
    min-height: 0;

    .edit-title-wrap {
        padding: 10px 16px 6px;

        .title-input {
            width: 100%;
            border: none;
            outline: none;
            font-size: 15px;
            font-weight: 700;
            color: #0f172a;
            background: transparent;

            &::placeholder {
                color: #94a3b8;
                font-weight: 500;
            }
        }
    }

    .content-textarea {
        flex: 1;
        width: 100%;
        border: none;
        outline: none;
        resize: none;
        padding: 10px 16px;
        font-size: 13.5px;
        line-height: 1.7;
        color: #1e293b;
        font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
        background: transparent;

        &::placeholder {
            color: #94a3b8;
        }
    }
}

.edit-toolbar {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 5px 14px;
    border-top: 1px solid #f1f5f9;
    border-bottom: 1px solid #f1f5f9;
    background: #fafbfc;
    flex-wrap: wrap;

    &.compact {
        padding: 4px 10px;
        border-top: none;
    }

    .tb-btn {
        border: 1px solid transparent;
        background: transparent;
        color: #475569;
        font-size: 11.5px;
        padding: 2px 7px;
        border-radius: 5px;
        cursor: pointer;
        transition: all 0.15s ease;

        &:hover {
            background: #eff6ff;
            border-color: #bfdbfe;
            color: #1d4ed8;
        }
    }
}

.memo-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 8px 16px;
    border-top: 1px solid #f1f5f9;
    background: #fcfcfd;
    font-size: 11.5px;
    color: #94a3b8;

    .footer-meta {
        display: flex;
        align-items: center;
        gap: 6px;
    }

    .footer-actions {
        display: flex;
        align-items: center;
        gap: 10px;

        .shortcut-hint {
            color: #94a3b8;
        }

        .save-now-btn {
            border: 1px solid #bfdbfe;
            background: #eff6ff;
            color: #1d4ed8;
            font-size: 11.5px;
            font-weight: 600;
            padding: 2px 10px;
            border-radius: 5px;
            cursor: pointer;
            transition: all 0.15s ease;

            &:hover {
                background: #2563eb;
                border-color: #2563eb;
                color: #ffffff;
            }

            &:disabled {
                opacity: 0.6;
                cursor: not-allowed;
            }
        }
    }
}

/* Markdown 预览排版样式 */
.memo-md-content {
    font-size: 13.5px;
    line-height: 1.75;
    color: #334155;
    word-break: break-word;

    :deep(.md-h1),
    :deep(.md-h2),
    :deep(.md-h3),
    :deep(.md-h4) {
        color: #0f172a;
        font-weight: 700;
        margin: 10px 0 6px;
        line-height: 1.4;
    }

    :deep(.md-h1) {
        font-size: 16px;
    }

    :deep(.md-h2) {
        font-size: 14.5px;
        border-left: 3px solid #3b82f6;
        padding-left: 8px;
    }

    :deep(.md-h3),
    :deep(.md-h4) {
        font-size: 13.5px;
    }

    :deep(.md-p) {
        margin: 0 0 8px;
    }

    :deep(.md-ul),
    :deep(.md-ol) {
        margin: 4px 0 10px;
        padding-left: 20px;

        li {
            margin: 3px 0;
        }
    }

    :deep(.md-task-list) {
        list-style: none;
        padding-left: 2px;

        .md-task-item {
            margin: 5px 0;

            &.is-done .md-task-label span {
                text-decoration: line-through;
                color: #94a3b8;
            }
        }

        .md-task-label {
            display: inline-flex;
            align-items: flex-start;
            gap: 8px;
            cursor: pointer;
        }

        .md-task-checkbox {
            margin-top: 4px;
            width: 14px;
            height: 14px;
            accent-color: #2563eb;
            cursor: pointer;
            flex-shrink: 0;
        }
    }

    :deep(.md-quote) {
        margin: 8px 0;
        padding: 6px 12px;
        border-left: 3px solid #93c5fd;
        background: #f8fafc;
        color: #475569;
        border-radius: 0 6px 6px 0;

        p {
            margin: 0;
        }
    }

    :deep(.md-inline-code) {
        background: #f1f5f9;
        color: #0f172a;
        padding: 1px 5px;
        border-radius: 4px;
        font-size: 12.5px;
    }

    :deep(.md-book-tag) {
        color: #1d4ed8;
        background: #eff6ff;
        padding: 1px 5px;
        border-radius: 4px;
        font-weight: 600;
    }

    :deep(.md-del) {
        color: #94a3b8;
    }

    :deep(.md-hr) {
        border: none;
        border-top: 1px solid #e2e8f0;
        margin: 10px 0;
    }

    :deep(.md-table-wrap) {
        overflow-x: auto;
        margin: 8px 0;
    }

    :deep(.md-table) {
        width: 100%;
        border-collapse: collapse;
        font-size: 12.5px;

        th,
        td {
            border: 1px solid #e2e8f0;
            padding: 5px 8px;
        }

        th {
            background: #f8fafc;
            font-weight: 600;
        }
    }
}

/* 全屏分屏弹窗样式 */
.split-workspace {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 16px;
    height: 62vh;
    min-height: 420px;

    .split-pane {
        border: 1px solid #e2e8f0;
        border-radius: 10px;
        display: flex;
        flex-direction: column;
        overflow: hidden;
        background: #ffffff;
    }

    .split-pane-header {
        background: #f8fafc;
        border-bottom: 1px solid #e2e8f0;
        display: flex;
        flex-direction: column;

        &.preview-hdr {
            flex-direction: row;
            align-items: center;
            justify-content: space-between;
            padding: 10px 14px;
            font-size: 12.5px;
            font-weight: 600;
            color: #475569;
        }
    }

    .split-title-input {
        width: 100%;
        border: none;
        outline: none;
        background: #ffffff;
        padding: 10px 14px;
        font-size: 15px;
        font-weight: 700;
        color: #0f172a;
        border-bottom: 1px solid #f1f5f9;
    }

    .split-textarea {
        flex: 1;
        width: 100%;
        border: none;
        outline: none;
        resize: none;
        padding: 14px 16px;
        font-size: 14px;
        line-height: 1.75;
        color: #1e293b;
        font-family: -apple-system, BlinkMacSystemFont, 'PingFang SC', 'Microsoft YaHei', sans-serif;
    }

    .split-preview-scroll {
        flex: 1;
        overflow-y: auto;
        padding: 16px 20px;

        .preview-title {
            margin-bottom: 12px;
            padding-bottom: 10px;
            border-bottom: 1px dashed #e2e8f0;
        }
    }
}

.dialog-footer-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;

    .footer-meta {
        font-size: 12px;
        color: #94a3b8;
    }

    .dialog-footer-btns {
        display: flex;
        align-items: center;
        gap: 8px;
    }
}

@media (max-width: 960px) {
    .split-workspace {
        grid-template-columns: 1fr;
        height: 70vh;
    }
}
</style>
