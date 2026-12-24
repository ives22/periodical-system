<template>
    <div class="refund-page">
        <!-- 顶部 4 格 KPI 汇总统计条（后两格始终统计当前自然月有效数据） -->
        <div class="summary-grid">
            <div
                class="summary-card clickable"
                :class="{ active: searchForm.status === REFUND_STATUS_PENDING }"
                @click="toggleStatusQuickFilter(REFUND_STATUS_PENDING)"
            >
                <div class="sum-icon amber">
                    <el-icon :size="18"><Clock /></el-icon>
                </div>
                <div class="sum-body">
                    <span class="sum-label">待退款申请</span>
                    <div class="sum-val-row">
                        <span class="sum-val">{{ summary.pending_count }}</span>
                        <span class="sum-unit">笔</span>
                    </div>
                </div>
            </div>

            <div
                class="summary-card clickable"
                :class="{ active: searchForm.status === REFUND_STATUS_REFUNDED }"
                @click="toggleStatusQuickFilter(REFUND_STATUS_REFUNDED)"
            >
                <div class="sum-icon emerald">
                    <el-icon :size="18"><CircleCheckFilled /></el-icon>
                </div>
                <div class="sum-body">
                    <span class="sum-label">已退款完成</span>
                    <div class="sum-val-row">
                        <span class="sum-val">{{ summary.refunded_count }}</span>
                        <span class="sum-unit">笔</span>
                    </div>
                </div>
            </div>

            <div class="summary-card">
                <div class="sum-icon rose">
                    <el-icon :size="18"><Wallet /></el-icon>
                </div>
                <div class="sum-body">
                    <span class="sum-label">本月退款总金额（{{ currentMonthLabel }}）</span>
                    <div class="sum-val-row">
                        <span class="sum-currency">¥</span>
                        <span class="sum-val">{{ formatMoney(summary.month_total_amount) }}</span>
                    </div>
                </div>
            </div>

            <div class="summary-card">
                <div class="sum-icon indigo">
                    <el-icon :size="18"><DataAnalysis /></el-icon>
                </div>
                <div class="sum-body">
                    <span class="sum-label">本月退款笔数（{{ currentMonthLabel }}）</span>
                    <div class="sum-val-row">
                        <span class="sum-val">{{ summary.month_total_count }}</span>
                        <span class="sum-unit">笔</span>
                    </div>
                </div>
            </div>
        </div>

        <!-- 主面板：筛选 + 表格 -->
        <el-card shadow="never" class="main-card">
            <!-- 顶部搜索条件区 -->
            <div class="toolbar">
                <div class="toolbar-filters">
                    <el-input
                        v-model="searchForm.keyword"
                        placeholder="搜索文章信息 / 收款人 / 退款账号 / 原因..."
                        clearable
                        prefix-icon="Search"
                        class="filter-input-lg"
                        @keyup.enter="handleSearch"
                        @clear="handleSearch"
                    />
                    <el-select
                        v-model="searchForm.status"
                        placeholder="退款状态"
                        clearable
                        class="filter-select"
                        @change="handleSearch"
                    >
                        <el-option label="待退款" :value="REFUND_STATUS_PENDING" />
                        <el-option label="已退款" :value="REFUND_STATUS_REFUNDED" />
                        <el-option label="已驳回" :value="REFUND_STATUS_REJECTED" />
                    </el-select>
                    <el-select
                        v-model="searchForm.refund_channel"
                        placeholder="退款方式"
                        clearable
                        class="filter-select"
                        @change="handleSearch"
                    >
                        <el-option label="微信" value="wechat" />
                        <el-option label="支付宝" value="alipay" />
                        <el-option label="银行卡" value="bank" />
                        <el-option label="其他" value="other" />
                    </el-select>
                    <el-input
                        v-if="canViewAll"
                        v-model="searchForm.submitter_name"
                        placeholder="提交人"
                        clearable
                        class="filter-input-sm"
                        @keyup.enter="handleSearch"
                        @clear="handleSearch"
                    />
                    <el-date-picker
                        v-model="createdDateRange"
                        type="daterange"
                        value-format="YYYY-MM-DD"
                        start-placeholder="开始日期"
                        end-placeholder="结束日期"
                        class="filter-daterange"
                        style="width: 240px; flex: 0 0 240px"
                        @change="handleSearch"
                    />
                    <el-button type="primary" @click="handleSearch">
                        <el-icon><Search /></el-icon>
                        <span>查询</span>
                    </el-button>
                    <el-button @click="handleReset">重置</el-button>
                </div>
            </div>

            <!-- 表格工具栏（与期刊/发票管理保持一致） -->
            <div class="table-toolbar">
                <div class="toolbar-left">
                    <h3 class="table-title">退款申请列表</h3>
                    <span class="total-pill">共 <strong>{{ total }}</strong> 条记录</span>
                </div>
                <div class="toolbar-right" v-if="userStore.hasPermission('refund:create')">
                    <el-button type="primary" :icon="Plus" @click="openCreateDialog">
                        新增退款申请
                    </el-button>
                </div>
            </div>

            <!-- 退款申请表格 -->
            <div class="table-container">
                <el-table
                    v-loading="loading"
                    :data="tableData"
                    stripe
                    style="width: 100%"
                    empty-text="暂无退款申请记录"
                >
                    <el-table-column label="文章信息" min-width="230" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div class="journal-title-cell">
                                <span class="journal-link" @click="openDetailDialog(row)">
                                    {{ row.article_info }}
                                </span>
                                <div class="journal-meta-badges">
                                    <span class="mini-badge" :class="channelBadgeClass(row.refund_channel)">
                                        {{ channelLabel(row.refund_channel) }}
                                    </span>
                                    <span v-if="row.has_qrcode" class="mini-badge sky">
                                        {{ row.qrcode_count > 1 ? `含${row.qrcode_count}张收款码` : '含收款码' }}
                                    </span>
                                    <span v-if="row.has_voucher" class="mini-badge emerald">已传凭证</span>
                                </div>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="退款金额" width="125" align="right">
                        <template #default="{ row }">
                            <span class="price-text">
                                <em class="currency">¥</em>{{ formatMoney(row.refund_amount) }}
                            </span>
                        </template>
                    </el-table-column>

                    <el-table-column label="收款人 / 退款账号" min-width="220" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div class="account-cell">
                                <div v-if="row.payee_name" class="payee-line">{{ row.payee_name }}</div>
                                <div class="account-line">
                                    <span v-if="row.refund_account" class="mono-text">{{ row.refund_account }}</span>
                                    <el-tooltip v-if="row.refund_account" content="复制退款账号" placement="top" :show-after="300">
                                        <el-icon class="mini-copy-icon" @click="handleCopyText('退款账号', row.refund_account)">
                                            <CopyDocument />
                                        </el-icon>
                                    </el-tooltip>
                                    <button
                                        v-if="row.has_qrcode && canDownload"
                                        type="button"
                                        class="qr-inline-btn"
                                        @click="handlePreviewFile(row, row.qrcode_file_name ? 'qrcode' : 'qrcode2')"
                                    >
                                        <el-icon :size="12"><Picture /></el-icon>
                                        <span>{{ row.qrcode_count > 1 ? `收款码×${row.qrcode_count}` : '收款码' }}</span>
                                    </button>
                                    <span v-if="!row.refund_account && !row.has_qrcode" class="empty-dash">-</span>
                                </div>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column prop="refund_reason" label="退款原因" min-width="140" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.refund_reason" class="content-text">{{ row.refund_reason }}</span>
                            <span v-else class="empty-dash">-</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="退款状态" width="105" align="center">
                        <template #default="{ row }">
                            <el-tooltip
                                v-if="row.status === REFUND_STATUS_REJECTED && row.reject_reason"
                                :content="`驳回原因：${row.reject_reason}`"
                                placement="top"
                            >
                                <span class="status-tag rejected">已驳回</span>
                            </el-tooltip>
                            <span v-else-if="row.status === REFUND_STATUS_REFUNDED" class="status-tag issued">已退款</span>
                            <span v-else class="status-tag pending">待退款</span>
                        </template>
                    </el-table-column>

                    <el-table-column prop="submitter_name" label="提交人" width="96" align="center" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span class="submitter-chip">{{ row.submitter_name || '-' }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="创建时间" width="150" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span class="time-muted">{{ formatTime(row.created_at) }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="退款时间" width="150" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.refunded_at" class="time-muted">{{ formatTime(row.refunded_at) }}</span>
                            <span v-else class="empty-dash">-</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="操作" width="260" fixed="right" align="center">
                        <template #default="{ row }">
                            <div class="operation-wrapper">
                                <el-tooltip content="查看详情" placement="top" :show-after="300">
                                    <button type="button" class="action-icon-btn view" @click="openDetailDialog(row)">
                                        <el-icon><View /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip v-if="canEditRow(row)" content="编辑退款申请" placement="top" :show-after="300">
                                    <button type="button" class="action-icon-btn edit" @click="openEditDialog(row)">
                                        <el-icon><Edit /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canProcess"
                                    :content="row.has_voucher ? '重新上传打款凭证' : '打款并上传凭证'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button type="button" class="action-icon-btn upload" @click="openVoucherDialog(row)">
                                        <el-icon><Upload /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canProcess && row.status === REFUND_STATUS_PENDING"
                                    content="驳回退款申请"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button type="button" class="action-icon-btn reject" @click="openRejectDialog(row)">
                                        <el-icon><CircleClose /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canDownload"
                                    :content="row.has_voucher ? '预览打款凭证' : '暂未上传打款凭证'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn copy"
                                        :disabled="!row.has_voucher"
                                        @click="handlePreviewFile(row, 'voucher')"
                                    >
                                        <el-icon><ZoomIn /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canDownload"
                                    :content="row.has_voucher ? '下载打款凭证' : '暂未上传打款凭证'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn download"
                                        :disabled="!row.has_voucher"
                                        @click="handleDownloadFile(row, 'voucher')"
                                    >
                                        <el-icon><Download /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip v-if="canDeleteRow(row)" content="删除记录" placement="top" :show-after="300">
                                    <button type="button" class="action-icon-btn delete" @click="handleDelete(row)">
                                        <el-icon><Delete /></el-icon>
                                    </button>
                                </el-tooltip>
                            </div>
                        </template>
                    </el-table-column>
                </el-table>
            </div>

            <!-- 分页 -->
            <div class="pagination-container">
                <el-pagination
                    v-model:current-page="searchForm.page_number"
                    v-model:page-size="searchForm.page_size"
                    :page-sizes="[10, 15, 30, 50]"
                    layout="total, sizes, prev, pager, next, jumper"
                    :total="total"
                    @size-change="fetchList"
                    @current-change="fetchList"
                />
            </div>
        </el-card>

        <!-- 1. 新增 / 编辑退款申请弹窗（支持 Ctrl+V 直接粘贴收款码截图） -->
        <el-dialog
            v-model="formDialogVisible"
            :title="editingId ? '编辑退款申请' : '新增退款申请'"
            width="620px"
            align-center
            destroy-on-close
            @closed="cleanupQrcodeLocalPreview"
        >
            <div class="dialog-scroll-body" @paste="handleFormPaste">
                <el-alert
                    v-if="editingRow && editingRow.status === REFUND_STATUS_REJECTED && editingRow.reject_reason"
                    type="error"
                    :closable="false"
                    show-icon
                    class="reject-alert"
                    :title="`财务驳回原因：${editingRow.reject_reason}`"
                    description="请核对修改以下信息，保存后将自动重新提交至「待退款」队列。"
                />

                <el-form
                    ref="refundFormRef"
                    :model="refundForm"
                    :rules="refundRules"
                    label-width="96px"
                    class="refund-form"
                >
                    <el-form-item label="文章信息" prop="article_info">
                        <el-input
                            v-model="refundForm.article_info"
                            placeholder="如：作者张三 -《基于xxx的研究》- 目标期刊《西部学刊》"
                            maxlength="500"
                        />
                    </el-form-item>

                    <el-row :gutter="16">
                        <el-col :span="12">
                            <el-form-item label="退款金额" prop="refund_amount">
                                <el-input-number
                                    v-model="refundForm.refund_amount"
                                    :min="0.01"
                                    :max="99999999"
                                    :precision="2"
                                    :step="100"
                                    controls-position="right"
                                    style="width: 100%"
                                />
                            </el-form-item>
                        </el-col>
                        <el-col :span="12">
                            <el-form-item label="收款人姓名" prop="payee_name">
                                <el-input
                                    v-model="refundForm.payee_name"
                                    placeholder="选填：转账核对姓名"
                                    maxlength="64"
                                />
                            </el-form-item>
                        </el-col>
                    </el-row>

                    <el-form-item label="退款方式" prop="refund_channel">
                        <el-radio-group v-model="refundForm.refund_channel">
                            <el-radio-button value="wechat">微信</el-radio-button>
                            <el-radio-button value="alipay">支付宝</el-radio-button>
                            <el-radio-button value="bank">银行卡</el-radio-button>
                            <el-radio-button value="other">其他</el-radio-button>
                        </el-radio-group>
                    </el-form-item>

                    <el-form-item label="退款账号" prop="refund_account">
                        <el-input
                            v-model="refundForm.refund_account"
                            placeholder="支付宝号 / 银行卡号+开户行（若下方上传收款码，此处可留空）"
                            maxlength="255"
                        />
                    </el-form-item>

                    <el-form-item label="收款码图片">
                        <div class="qrcode-upload-box">
                            <div v-if="activeQrSlotCount > 0" class="qr-slots-grid">
                                <template v-for="(slot, idx) in qrSlots" :key="idx">
                                    <div v-if="slot.previewUrl" class="qr-preview-card">
                                        <span class="qr-slot-tag">图{{ idx + 1 }}</span>
                                        <el-image
                                            :src="slot.previewUrl"
                                            :preview-src-list="activeQrPreviewList"
                                            :initial-index="getQrPreviewIndex(idx)"
                                            preview-teleported
                                            fit="contain"
                                            class="qr-thumb"
                                        />
                                        <div class="qr-preview-ops">
                                            <span class="qr-file-label">{{ slot.label }}</span>
                                            <el-button link type="danger" size="small" @click="handleClearQrcode(idx)">
                                                移除图片
                                            </el-button>
                                        </div>
                                    </div>
                                </template>

                                <el-upload
                                    v-if="activeQrSlotCount < 2"
                                    drag
                                    action="#"
                                    :auto-upload="false"
                                    :show-file-list="false"
                                    accept=".png,.jpg,.jpeg,.webp"
                                    :on-change="handleQrcodeFileChange"
                                    class="qr-add-more-uploader"
                                >
                                    <div class="add-more-inner">
                                        <el-icon :size="20"><Plus /></el-icon>
                                        <span>添加第 2 张（点击/拖拽/Ctrl+V）</span>
                                    </div>
                                </el-upload>
                            </div>
                            <el-upload
                                v-else
                                ref="qrcodeUploadRef"
                                drag
                                multiple
                                action="#"
                                :auto-upload="false"
                                :show-file-list="false"
                                accept=".png,.jpg,.jpeg,.webp"
                                :on-change="handleQrcodeFileChange"
                                class="compact-uploader"
                            >
                                <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
                                <div class="el-upload__text">
                                    拖拽收款码图片到此、<em>点击选择</em>，或按 <strong>Ctrl+V</strong> 粘贴截图（最多 2 张，如微信+支付宝）
                                </div>
                                <template #tip>
                                    <div class="el-upload__tip">支持 PNG / JPG / WEBP，最多上传 2 张；退款账号与收款码至少提供一项</div>
                                </template>
                            </el-upload>
                            <div v-if="activeQrSlotCount > 0" class="qr-slots-tip">
                                已添加 {{ activeQrSlotCount }} / 2 张收款码图片（支持 Ctrl+V 继续粘贴）
                            </div>
                        </div>
                    </el-form-item>

                    <el-form-item label="退款原因" prop="refund_reason">
                        <el-input
                            v-model="refundForm.refund_reason"
                            placeholder="请选择下方快捷标签或手动输入退款原因"
                            maxlength="255"
                        />
                        <div class="reason-chips">
                            <span
                                v-for="r in QUICK_REASONS"
                                :key="r"
                                class="reason-chip"
                                :class="{ active: refundForm.refund_reason === r }"
                                @click="refundForm.refund_reason = r"
                            >
                                {{ r }}
                            </span>
                        </div>
                    </el-form-item>

                    <el-form-item label="备注说明" prop="remark">
                        <el-input
                            v-model="refundForm.remark"
                            type="textarea"
                            :rows="2"
                            placeholder="选填：原收款时间/渠道、客户微信名、定金或全款说明等"
                        />
                    </el-form-item>
                </el-form>
            </div>

            <template #footer>
                <el-button @click="formDialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="submitting" @click="handleSubmitForm">
                    {{ editingId ? '保存修改' : '提交退款申请' }}
                </el-button>
            </template>
        </el-dialog>

        <!-- 2. 财务一体化扫码打款 & 上传凭证弹窗（角色 B） -->
        <el-dialog
            v-model="voucherDialogVisible"
            :title="voucherTarget?.has_voucher ? '重新上传退款凭证' : '确认打款并上传退款凭证'"
            width="660px"
            align-center
            destroy-on-close
            @closed="cleanupVoucherDialogUrls"
        >
            <div v-if="voucherTarget" class="voucher-dialog-body dialog-scroll-body" @paste="handleVoucherPaste">
                <!-- 打款信息核对 + 内嵌高清收款码 -->
                <div class="payout-verify-card">
                    <div class="payout-info-col">
                        <div class="payout-amount-banner">
                            <span class="pa-label">应退金额</span>
                            <span class="pa-val">¥{{ formatMoney(voucherTarget.refund_amount) }}</span>
                            <span class="mini-badge" :class="channelBadgeClass(voucherTarget.refund_channel)">
                                {{ channelLabel(voucherTarget.refund_channel) }}
                            </span>
                        </div>
                        <div class="info-line">
                            <span class="k">文章信息</span>
                            <span class="v">{{ voucherTarget.article_info }}</span>
                        </div>
                        <div v-if="voucherTarget.payee_name" class="info-line">
                            <span class="k">收款姓名</span>
                            <span class="v">{{ voucherTarget.payee_name }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('收款人姓名', voucherTarget.payee_name)">
                                复制
                            </el-button>
                        </div>
                        <div v-if="voucherTarget.refund_account" class="info-line">
                            <span class="k">退款账号</span>
                            <span class="v mono-text">{{ voucherTarget.refund_account }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('退款账号', voucherTarget.refund_account)">
                                复制
                            </el-button>
                        </div>
                        <div v-if="voucherTarget.refund_reason" class="info-line">
                            <span class="k">退款原因</span>
                            <span class="v">{{ voucherTarget.refund_reason }}</span>
                        </div>
                    </div>

                    <!-- 若有收款码（支持 1~2 张），直接高清内嵌方便手机扫码打款 -->
                    <div
                        v-if="voucherTarget.has_qrcode"
                        v-loading="voucherQrLoading"
                        class="payout-qr-col"
                        :class="{ 'is-dual': voucherQrList.length > 1 }"
                    >
                        <div class="payout-qr-list">
                            <div v-for="(item, idx) in voucherQrList" :key="item.kind" class="payout-qr-item">
                                <el-image
                                    :src="item.url"
                                    :preview-src-list="voucherQrList.map((q) => q.url)"
                                    :initial-index="idx"
                                    preview-teleported
                                    fit="contain"
                                    class="payout-qr-img"
                                />
                                <span v-if="voucherQrList.length > 1" class="qr-idx-badge">收款码 {{ idx + 1 }}</span>
                            </div>
                        </div>
                        <span class="qr-scan-tip">手机扫码打款（点击放大）</span>
                    </div>
                </div>

                <!-- 退款打款凭证上传区（支持 Ctrl+V 粘贴截图） -->
                <div class="voucher-upload-section">
                    <div v-if="voucherFile" class="selected-voucher-bar">
                        <span class="file-name-tag">
                            <el-icon><Document /></el-icon>
                            <span>{{ voucherFile.name }}</span>
                            <span class="file-size">({{ formatFileSize(voucherFile.size) }})</span>
                        </span>
                        <el-button link type="danger" size="small" @click="voucherFile = null">移除</el-button>
                    </div>
                    <el-upload
                        v-else
                        drag
                        action="#"
                        :auto-upload="false"
                        :show-file-list="false"
                        accept=".pdf,.png,.jpg,.jpeg,.webp"
                        :on-change="handleVoucherFileChange"
                        class="compact-uploader"
                    >
                        <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
                        <div class="el-upload__text">
                            拖入打款凭证、<em>点击选择</em>，或按 <strong>Ctrl+V</strong> 直接粘贴转账截图
                        </div>
                        <template #tip>
                            <div class="el-upload__tip">支持 PNG / JPG / WEBP / PDF，最大 20MB；上传后自动流转为「已退款」</div>
                        </template>
                    </el-upload>
                </div>

                <el-form label-width="86px" class="upload-extra-form">
                    <el-form-item label="退款时间">
                        <el-date-picker
                            v-model="voucherForm.refunded_at"
                            type="datetime"
                            value-format="YYYY-MM-DD HH:mm:ss"
                            placeholder="默认取当前提交时间"
                            style="width: 100%"
                        />
                    </el-form-item>
                    <el-form-item label="补充备注">
                        <el-input
                            v-model="voucherForm.remark"
                            type="textarea"
                            :rows="2"
                            placeholder="可补充打款流水号或说明"
                        />
                    </el-form-item>
                </el-form>
            </div>

            <template #footer>
                <el-button @click="voucherDialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="uploadingVoucher" @click="handleConfirmUploadVoucher">
                    确认上传并标记已退款
                </el-button>
            </template>
        </el-dialog>

        <!-- 3. 驳回原因弹窗 -->
        <el-dialog v-model="rejectDialogVisible" title="驳回退款申请" width="460px" align-center destroy-on-close>
            <el-form label-position="top">
                <el-form-item label="驳回原因（必填，提交人修正后可重新提交）">
                    <el-input
                        v-model="rejectReason"
                        type="textarea"
                        :rows="3"
                        maxlength="500"
                        show-word-limit
                        placeholder="例如：收款码已过期 / 金额与原收款记录不符，请核对后重新提交"
                    />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="rejectDialogVisible = false">取消</el-button>
                <el-button type="warning" :loading="rejecting" @click="handleConfirmReject">确认驳回</el-button>
            </template>
        </el-dialog>

        <!-- 4. 详情弹窗 -->
        <el-dialog v-model="detailDialogVisible" title="退款申请详情" width="680px" align-center destroy-on-close>
            <div v-if="detailData" class="detail-body dialog-scroll-body">
                <el-alert
                    v-if="detailData.status === REFUND_STATUS_REJECTED && detailData.reject_reason"
                    type="error"
                    :closable="false"
                    show-icon
                    class="reject-alert"
                    :title="`驳回原因：${detailData.reject_reason}`"
                />

                <el-descriptions :column="2" border class="refund-detail-desc">
                    <el-descriptions-item label="文章信息" :span="2">
                        <div class="desc-copy-row">
                            <span>{{ detailData.article_info }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('文章信息', detailData.article_info)">
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="退款金额">
                        <span class="price-text"><em class="currency">¥</em>{{ formatMoney(detailData.refund_amount) }}</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="退款状态">
                        <span v-if="detailData.status === REFUND_STATUS_REFUNDED" class="status-tag issued">已退款</span>
                        <span v-else-if="detailData.status === REFUND_STATUS_REJECTED" class="status-tag rejected">已驳回</span>
                        <span v-else class="status-tag pending">待退款</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="退款方式">{{ channelLabel(detailData.refund_channel) }}</el-descriptions-item>
                    <el-descriptions-item label="收款人姓名">{{ detailData.payee_name || '-' }}</el-descriptions-item>

                    <el-descriptions-item label="退款账号" :span="2">
                        <div class="desc-copy-row">
                            <span class="mono-text">{{ detailData.refund_account || '-' }}</span>
                            <el-button
                                v-if="detailData.refund_account"
                                link
                                type="primary"
                                size="small"
                                @click="handleCopyText('退款账号', detailData.refund_account)"
                            >
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="退款原因" :span="2">{{ detailData.refund_reason || '-' }}</el-descriptions-item>

                    <el-descriptions-item label="提交人">{{ detailData.submitter_name || '-' }}</el-descriptions-item>
                    <el-descriptions-item label="创建时间">{{ formatTime(detailData.created_at) }}</el-descriptions-item>

                    <el-descriptions-item label="财务处理人">{{ detailData.processor_name || '-' }}</el-descriptions-item>
                    <el-descriptions-item label="退款时间">
                        {{ detailData.refunded_at ? formatTime(detailData.refunded_at) : '未退款' }}
                    </el-descriptions-item>

                    <el-descriptions-item label="收款码图片" :span="2">
                        <div v-if="detailData.has_qrcode" class="multi-file-list">
                            <div v-if="detailData.qrcode_file_name || (detailData.has_qrcode && !detailData.has_qrcode2)" class="file-bar">
                                <span class="file-name-tag">
                                    <el-icon><Picture /></el-icon>
                                    <span>{{ detailData.qrcode_file_name || `收款码1.${detailData.qrcode_file_ext}` }}</span>
                                    <span class="file-size">({{ formatFileSize(detailData.qrcode_file_size) }})</span>
                                </span>
                                <div class="file-bar-ops">
                                    <el-button v-if="canDownload" type="primary" size="small" plain @click="handlePreviewFile(detailData, 'qrcode')">
                                        查看收款码
                                    </el-button>
                                    <el-button v-if="canDownload" type="primary" size="small" @click="handleDownloadFile(detailData, 'qrcode')">
                                        下载
                                    </el-button>
                                </div>
                            </div>
                            <div v-if="detailData.has_qrcode2" class="file-bar">
                                <span class="file-name-tag">
                                    <el-icon><Picture /></el-icon>
                                    <span>{{ detailData.qrcode2_file_name || `收款码2.${detailData.qrcode2_file_ext}` }}</span>
                                    <span class="file-size">({{ formatFileSize(detailData.qrcode2_file_size) }})</span>
                                </span>
                                <div class="file-bar-ops">
                                    <el-button v-if="canDownload" type="primary" size="small" plain @click="handlePreviewFile(detailData, 'qrcode2')">
                                        查看收款码2
                                    </el-button>
                                    <el-button v-if="canDownload" type="primary" size="small" @click="handleDownloadFile(detailData, 'qrcode2')">
                                        下载
                                    </el-button>
                                </div>
                            </div>
                        </div>
                        <span v-else class="muted-text">未上传收款码图片</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="打款凭证" :span="2">
                        <div v-if="detailData.has_voucher" class="file-bar">
                            <span class="file-name-tag">
                                <el-icon><Document /></el-icon>
                                <span>{{ detailData.voucher_file_name || `退款凭证.${detailData.voucher_file_ext}` }}</span>
                                <span class="file-size">({{ formatFileSize(detailData.voucher_file_size) }})</span>
                            </span>
                            <div class="file-bar-ops">
                                <el-button v-if="canDownload" type="primary" size="small" plain @click="handlePreviewFile(detailData, 'voucher')">
                                    在线预览
                                </el-button>
                                <el-button v-if="canDownload" type="primary" size="small" @click="handleDownloadFile(detailData, 'voucher')">
                                    下载凭证
                                </el-button>
                            </div>
                        </div>
                        <span v-else class="muted-text">尚未上传打款凭证</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="备注说明" :span="2">
                        <div class="remark-text">{{ detailData.remark || '无' }}</div>
                    </el-descriptions-item>
                </el-descriptions>
            </div>

            <template #footer>
                <el-button @click="detailDialogVisible = false">关闭</el-button>
            </template>
        </el-dialog>

        <!-- 5. 附件高清在线预览弹窗（收款码 1/2 / 打款凭证图片或 PDF） -->
        <el-dialog
            v-model="previewDialogVisible"
            :title="`${previewKind === 'voucher' ? '退款凭证预览' : previewKind === 'qrcode2' ? '收款码 2 预览' : '收款码预览'} · ${previewTarget?.article_info || ''}`"
            width="72%"
            align-center
            @closed="revokePreviewUrl"
        >
            <div
                v-if="previewTarget && previewKind !== 'voucher' && previewTarget.qrcode_count > 1"
                class="preview-qr-switcher"
            >
                <el-radio-group v-model="previewKind" size="small" @change="handleSwitchPreviewQr">
                    <el-radio-button value="qrcode">收款码 1</el-radio-button>
                    <el-radio-button value="qrcode2">收款码 2</el-radio-button>
                </el-radio-group>
            </div>
            <div v-loading="previewLoading" class="preview-stage">
                <template v-if="previewBlobUrl">
                    <iframe
                        v-if="previewFileType === 'pdf'"
                        :src="previewBlobUrl"
                        class="preview-pdf-frame"
                        title="凭证 PDF 预览"
                    ></iframe>
                    <div v-else class="preview-image-wrap">
                        <el-image
                            :src="previewBlobUrl"
                            :preview-src-list="[previewBlobUrl]"
                            preview-teleported
                            fit="contain"
                            class="preview-img"
                        />
                    </div>
                </template>
            </div>
            <template #footer>
                <el-button @click="previewDialogVisible = false">关闭</el-button>
                <el-button
                    v-if="previewTarget"
                    type="primary"
                    @click="handleDownloadFile(previewTarget, previewKind)"
                >
                    下载文件
                </el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, onBeforeUnmount } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules, type UploadFile } from 'element-plus'
import {
    Clock,
    CircleCheckFilled,
    Wallet,
    DataAnalysis,
    Search,
    Plus,
    CopyDocument,
    Picture,
    UploadFilled,
    Document,
    View,
    Edit,
    Upload,
    CircleClose,
    ZoomIn,
    Download,
    Delete,
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import useUserStore from '@/store/modules/user'
import { copyTextToClipboard } from '@/utils/clipboard'
import {
    REFUND_STATUS_PENDING,
    REFUND_STATUS_REFUNDED,
    REFUND_STATUS_REJECTED,
    reqRefundList,
    reqCreateRefund,
    reqUpdateRefund,
    reqUploadRefundVoucher,
    reqRejectRefund,
    reqDeleteRefund,
    reqRefundFileBlob,
    type RefundChannel,
    type RefundFileKind,
    type RefundItem,
    type RefundSummary,
} from '@/api/refund'

defineOptions({
    name: 'RefundManage',
})

const userStore = useUserStore()
const currentMonthLabel = `${dayjs().month() + 1}月`
const QUICK_REASONS = ['期刊退稿', '排期延期撤稿', '审核/查重未通过', '多收差价退还', '客户取消发表']

const canProcess = computed(() => userStore.hasPermission('refund:process'))
const canViewAll = computed(() => userStore.hasPermission('refund:view_all') || canProcess.value)
const canDownload = computed(() => userStore.hasPermission('refund:download'))

const canEditRow = (row: RefundItem) => {
    if (!userStore.hasPermission('refund:update')) return false
    if (canProcess.value) return true
    return row.status !== REFUND_STATUS_REFUNDED
}

const canDeleteRow = (row: RefundItem) => {
    if (!userStore.hasPermission('refund:delete')) return false
    if (canProcess.value) return true
    return row.status !== REFUND_STATUS_REFUNDED
}

const channelLabel = (ch: string) => {
    switch (ch) {
        case 'wechat':
            return '微信'
        case 'alipay':
            return '支付宝'
        case 'bank':
            return '银行卡'
        default:
            return '其他'
    }
}

const channelBadgeClass = (ch: string) => {
    switch (ch) {
        case 'wechat':
            return 'emerald'
        case 'alipay':
            return 'sky'
        case 'bank':
            return 'amber-special'
        default:
            return 'slate'
    }
}

const formatMoney = (val: number | undefined | null) => {
    const num = Number(val || 0)
    return num.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const formatTime = (ts: number) => {
    if (!ts) return '-'
    return dayjs(ts * 1000).format('YYYY-MM-DD HH:mm')
}

const formatFileSize = (bytes: number) => {
    if (!bytes) return '0 B'
    if (bytes < 1024) return `${bytes} B`
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

const loading = ref(false)
const tableData = ref<RefundItem[]>([])
const total = ref(0)
const summary = reactive<RefundSummary>({
    pending_count: 0,
    refunded_count: 0,
    rejected_count: 0,
    month_total_amount: 0,
    month_total_count: 0,
})

const createdDateRange = ref<[string, string] | null>(null)
const searchForm = reactive({
    page_number: 1,
    page_size: 15,
    keyword: '',
    status: null as number | null,
    refund_channel: '',
    submitter_name: '',
})

const fetchList = async () => {
    loading.value = true
    try {
        const res = await reqRefundList({
            page_number: searchForm.page_number,
            page_size: searchForm.page_size,
            keyword: searchForm.keyword.trim() || undefined,
            status: searchForm.status,
            refund_channel: searchForm.refund_channel || undefined,
            submitter_name: searchForm.submitter_name.trim() || undefined,
            created_start: createdDateRange.value?.[0] || undefined,
            created_end: createdDateRange.value?.[1] || undefined,
        })
        if (res.code === 200 && res.data) {
            tableData.value = res.data.items || []
            total.value = res.data.total || 0
            Object.assign(summary, res.data.summary || {})
        }
    } finally {
        loading.value = false
    }
}

const handleSearch = () => {
    searchForm.page_number = 1
    fetchList()
}

const handleReset = () => {
    searchForm.keyword = ''
    searchForm.status = null
    searchForm.refund_channel = ''
    searchForm.submitter_name = ''
    createdDateRange.value = null
    searchForm.page_number = 1
    fetchList()
}

const toggleStatusQuickFilter = (statusVal: number) => {
    searchForm.status = searchForm.status === statusVal ? null : statusVal
    handleSearch()
}

const handleCopyText = async (label: string, text: string) => {
    if (!text) return
    const ok = await copyTextToClipboard(text)
    if (ok) {
        ElMessage.success(`已复制${label}`)
    } else {
        ElMessage.error('复制失败')
    }
}

// ========== 新增 / 编辑退款申请 ==========
const formDialogVisible = ref(false)
const submitting = ref(false)
const editingId = ref<number | null>(null)
const editingRow = ref<RefundItem | null>(null)
const refundFormRef = ref<FormInstance>()

const refundForm = reactive({
    article_info: '',
    refund_amount: 0,
    refund_channel: 'wechat' as RefundChannel,
    payee_name: '',
    refund_account: '',
    refund_reason: '',
    remark: '',
})

interface QrSlot {
    file: File | null
    previewUrl: string
    label: string
    hasExisting: boolean
    removed: boolean
}

const createEmptyQrSlot = (): QrSlot => ({
    file: null,
    previewUrl: '',
    label: '',
    hasExisting: false,
    removed: false,
})

const qrSlots = reactive<[QrSlot, QrSlot]>([createEmptyQrSlot(), createEmptyQrSlot()])

const activeQrSlotCount = computed(() => qrSlots.filter((s) => Boolean(s.previewUrl)).length)
const activeQrPreviewList = computed(() => qrSlots.filter((s) => Boolean(s.previewUrl)).map((s) => s.previewUrl))
const getQrPreviewIndex = (slotIdx: number) => {
    const targetUrl = qrSlots[slotIdx]?.previewUrl
    const idx = activeQrPreviewList.value.indexOf(targetUrl)
    return idx >= 0 ? idx : 0
}

const refundRules: FormRules = {
    article_info: [{ required: true, message: '请输入文章信息', trigger: 'blur' }],
    refund_amount: [
        {
            required: true,
            validator: (_rule, value, callback) => {
                if (!value || Number(value) <= 0) {
                    callback(new Error('退款金额必须大于 0'))
                } else {
                    callback()
                }
            },
            trigger: 'change',
        },
    ],
}

const cleanupQrcodeLocalPreview = () => {
    qrSlots.forEach((slot) => {
        if (slot.previewUrl) {
            URL.revokeObjectURL(slot.previewUrl)
            slot.previewUrl = ''
        }
    })
}

const resetQrSlots = () => {
    cleanupQrcodeLocalPreview()
    qrSlots.forEach((slot) => {
        slot.file = null
        slot.label = ''
        slot.hasExisting = false
        slot.removed = false
    })
}

const addLocalQrcodeFile = (file: File): boolean => {
    if (file.size > 20 * 1024 * 1024) {
        ElMessage.error('图片大小不能超过 20MB')
        return false
    }
    const emptyIdx = qrSlots.findIndex((s) => !s.previewUrl)
    if (emptyIdx === -1) {
        ElMessage.warning('最多支持上传 2 张收款码图片，请先移除其中一张')
        return false
    }
    const slot = qrSlots[emptyIdx]
    slot.file = file
    slot.previewUrl = URL.createObjectURL(file)
    slot.label = file.name || `收款码${emptyIdx + 1}.png`
    slot.removed = false
    return true
}

const handleQrcodeFileChange = (file: UploadFile) => {
    if (file.raw) {
        addLocalQrcodeFile(file.raw)
    }
}

const handleFormPaste = (e: ClipboardEvent) => {
    const items = e.clipboardData?.items
    if (!items) return
    for (let i = 0; i < items.length; i++) {
        if (items[i].type.startsWith('image/')) {
            const f = items[i].getAsFile()
            if (f) {
                const ext = f.type.split('/')[1] || 'png'
                const named = new File([f], `收款码_${dayjs().format('HHmmss')}.${ext}`, { type: f.type })
                if (addLocalQrcodeFile(named)) {
                    ElMessage.success(`已粘贴收款码截图（${activeQrSlotCount.value}/2）`)
                }
                e.preventDefault()
                return
            }
        }
    }
}

const handleClearQrcode = (slotIdx: number) => {
    const slot = qrSlots[slotIdx]
    if (!slot) return
    if (slot.previewUrl) {
        URL.revokeObjectURL(slot.previewUrl)
        slot.previewUrl = ''
    }
    slot.file = null
    slot.label = ''
    if (slot.hasExisting) {
        slot.removed = true
    }
}

const openCreateDialog = () => {
    editingId.value = null
    editingRow.value = null
    Object.assign(refundForm, {
        article_info: '',
        refund_amount: 0,
        refund_channel: 'wechat' as RefundChannel,
        payee_name: '',
        refund_account: '',
        refund_reason: '',
        remark: '',
    })
    resetQrSlots()
    formDialogVisible.value = true
}

const openEditDialog = async (row: RefundItem) => {
    editingId.value = row.id
    editingRow.value = row
    Object.assign(refundForm, {
        article_info: row.article_info,
        refund_amount: Number(row.refund_amount || 0),
        refund_channel: (row.refund_channel || 'wechat') as RefundChannel,
        payee_name: row.payee_name || '',
        refund_account: row.refund_account || '',
        refund_reason: row.refund_reason || '',
        remark: row.remark || '',
    })
    resetQrSlots()
    const hasSlot1 = Boolean(row.qrcode_file_name || (row.has_qrcode && !row.has_qrcode2))
    const hasSlot2 = Boolean(row.has_qrcode2)
    qrSlots[0].hasExisting = hasSlot1
    qrSlots[1].hasExisting = hasSlot2
    formDialogVisible.value = true

    if (canDownload.value) {
        const tasks: Promise<void>[] = []
        if (hasSlot1) {
            tasks.push(
                reqRefundFileBlob(row.id, 'qrcode', 'preview')
                    .then((blob) => {
                        qrSlots[0].previewUrl = URL.createObjectURL(blob)
                        qrSlots[0].label = row.qrcode_file_name || `已上传收款码1.${row.qrcode_file_ext || 'png'}`
                    })
                    .catch(() => {}),
            )
        }
        if (hasSlot2) {
            tasks.push(
                reqRefundFileBlob(row.id, 'qrcode2', 'preview')
                    .then((blob) => {
                        qrSlots[1].previewUrl = URL.createObjectURL(blob)
                        qrSlots[1].label = row.qrcode2_file_name || `已上传收款码2.${row.qrcode2_file_ext || 'png'}`
                    })
                    .catch(() => {}),
            )
        }
        await Promise.all(tasks)
    }
}

const handleSubmitForm = async () => {
    if (!refundFormRef.value) return
    try {
        await refundFormRef.value.validate()
    } catch {
        return
    }

    const hasAccountText = refundForm.refund_account.trim().length > 0
    const willHaveQr1 = Boolean(qrSlots[0].file) || (qrSlots[0].hasExisting && !qrSlots[0].removed)
    const willHaveQr2 = Boolean(qrSlots[1].file) || (qrSlots[1].hasExisting && !qrSlots[1].removed)
    if (!hasAccountText && !willHaveQr1 && !willHaveQr2) {
        ElMessage.warning('请填写退款账号或上传收款码图片（至少提供一项）')
        return
    }

    submitting.value = true
    try {
        const payload = {
            article_info: refundForm.article_info.trim(),
            refund_amount: Number(refundForm.refund_amount || 0),
            refund_channel: refundForm.refund_channel,
            payee_name: refundForm.payee_name.trim(),
            refund_account: refundForm.refund_account.trim(),
            refund_reason: refundForm.refund_reason.trim(),
            remark: refundForm.remark.trim(),
            qrcode_file: qrSlots[0].file,
            qrcode_file_2: qrSlots[1].file,
            remove_qrcode: qrSlots[0].removed,
            remove_qrcode2: qrSlots[1].removed,
        }
        const res = editingId.value
            ? await reqUpdateRefund(editingId.value, payload)
            : await reqCreateRefund(payload)
        if (res.code === 200) {
            ElMessage.success(editingId.value ? '退款申请已更新' : '退款申请已提交')
            formDialogVisible.value = false
            fetchList()
        } else {
            ElMessage.error(res.msg || '操作失败')
        }
    } finally {
        submitting.value = false
    }
}

// ========== 财务一体化扫码打款 & 上传打款凭证 ==========
const voucherDialogVisible = ref(false)
const uploadingVoucher = ref(false)
const voucherTarget = ref<RefundItem | null>(null)
const voucherFile = ref<File | null>(null)
const voucherQrList = ref<Array<{ kind: 'qrcode' | 'qrcode2'; url: string }>>([])
const voucherQrLoading = ref(false)
const voucherForm = reactive({
    refunded_at: '',
    remark: '',
})

const cleanupVoucherDialogUrls = () => {
    voucherQrList.value.forEach((item) => {
        if (item.url) URL.revokeObjectURL(item.url)
    })
    voucherQrList.value = []
    voucherFile.value = null
}

const openVoucherDialog = async (row: RefundItem) => {
    cleanupVoucherDialogUrls()
    voucherTarget.value = row
    voucherForm.refunded_at = row.refunded_at
        ? dayjs(row.refunded_at * 1000).format('YYYY-MM-DD HH:mm:ss')
        : dayjs().format('YYYY-MM-DD HH:mm:ss')
    voucherForm.remark = row.remark || ''
    voucherDialogVisible.value = true

    if (row.has_qrcode) {
        voucherQrLoading.value = true
        try {
            const loaded: Array<{ kind: 'qrcode' | 'qrcode2'; url: string }> = []
            const hasSlot1 = Boolean(row.qrcode_file_name || (row.has_qrcode && !row.has_qrcode2))
            if (hasSlot1) {
                try {
                    const blob = await reqRefundFileBlob(row.id, 'qrcode', 'preview')
                    loaded.push({ kind: 'qrcode', url: URL.createObjectURL(blob) })
                } catch {
                    // ignore
                }
            }
            if (row.has_qrcode2) {
                try {
                    const blob2 = await reqRefundFileBlob(row.id, 'qrcode2', 'preview')
                    loaded.push({ kind: 'qrcode2', url: URL.createObjectURL(blob2) })
                } catch {
                    // ignore
                }
            }
            voucherQrList.value = loaded
        } finally {
            voucherQrLoading.value = false
        }
    }
}

const handleVoucherFileChange = (file: UploadFile) => {
    if (!file.raw) return
    if (file.raw.size > 20 * 1024 * 1024) {
        ElMessage.error('文件大小不能超过 20MB')
        return
    }
    voucherFile.value = file.raw
}

const handleVoucherPaste = (e: ClipboardEvent) => {
    const items = e.clipboardData?.items
    if (!items) return
    for (let i = 0; i < items.length; i++) {
        if (items[i].type.startsWith('image/')) {
            const f = items[i].getAsFile()
            if (f) {
                const ext = f.type.split('/')[1] || 'png'
                voucherFile.value = new File([f], `退款凭证_${dayjs().format('HHmmss')}.${ext}`, { type: f.type })
                ElMessage.success('已粘贴打款凭证截图')
                e.preventDefault()
                return
            }
        }
    }
}

const handleConfirmUploadVoucher = async () => {
    if (!voucherTarget.value) return
    if (!voucherFile.value) {
        ElMessage.warning('请先选择或粘贴退款打款凭证（图片或 PDF）')
        return
    }
    uploadingVoucher.value = true
    try {
        const ts = voucherForm.refunded_at ? dayjs(voucherForm.refunded_at).unix() : undefined
        const res = await reqUploadRefundVoucher(voucherTarget.value.id, voucherFile.value, {
            refunded_at: ts,
            remark: voucherForm.remark,
        })
        if (res.code === 200) {
            ElMessage.success('打款凭证上传成功，状态已更新为「已退款」')
            voucherDialogVisible.value = false
            fetchList()
        } else {
            ElMessage.error(res.msg || '上传失败')
        }
    } finally {
        uploadingVoucher.value = false
    }
}

// ========== 驳回 ==========
const rejectDialogVisible = ref(false)
const rejecting = ref(false)
const rejectTarget = ref<RefundItem | null>(null)
const rejectReason = ref('')

const openRejectDialog = (row: RefundItem) => {
    rejectTarget.value = row
    rejectReason.value = ''
    rejectDialogVisible.value = true
}

const handleConfirmReject = async () => {
    if (!rejectTarget.value) return
    if (!rejectReason.value.trim()) {
        ElMessage.warning('请填写驳回原因')
        return
    }
    rejecting.value = true
    try {
        const res = await reqRejectRefund(rejectTarget.value.id, rejectReason.value.trim())
        if (res.code === 200) {
            ElMessage.success('已驳回该退款申请')
            rejectDialogVisible.value = false
            fetchList()
        } else {
            ElMessage.error(res.msg || '驳回失败')
        }
    } finally {
        rejecting.value = false
    }
}

// ========== 详情 ==========
const detailDialogVisible = ref(false)
const detailData = ref<RefundItem | null>(null)

const openDetailDialog = (row: RefundItem) => {
    detailData.value = row
    detailDialogVisible.value = true
}

// ========== 预览与下载 ==========
const previewDialogVisible = ref(false)
const previewLoading = ref(false)
const previewTarget = ref<RefundItem | null>(null)
const previewKind = ref<RefundFileKind>('voucher')
const previewBlobUrl = ref('')

const previewFileType = computed<'pdf' | 'image'>(() => {
    const ext =
        previewKind.value === 'qrcode'
            ? (previewTarget.value?.qrcode_file_ext || '').toLowerCase()
            : previewKind.value === 'qrcode2'
              ? (previewTarget.value?.qrcode2_file_ext || '').toLowerCase()
              : (previewTarget.value?.voucher_file_ext || '').toLowerCase()
    return ext === 'pdf' ? 'pdf' : 'image'
})

const revokePreviewUrl = () => {
    if (previewBlobUrl.value) {
        URL.revokeObjectURL(previewBlobUrl.value)
        previewBlobUrl.value = ''
    }
}

const loadPreviewBlob = async (row: RefundItem, kind: RefundFileKind) => {
    revokePreviewUrl()
    previewLoading.value = true
    try {
        const blob = await reqRefundFileBlob(row.id, kind, 'preview')
        previewBlobUrl.value = URL.createObjectURL(blob)
    } catch (err: any) {
        ElMessage.error(err?.message || '预览加载失败')
        previewDialogVisible.value = false
    } finally {
        previewLoading.value = false
    }
}

const handlePreviewFile = async (row: RefundItem, kind: RefundFileKind) => {
    previewTarget.value = row
    previewKind.value = kind
    previewDialogVisible.value = true
    await loadPreviewBlob(row, kind)
}

const handleSwitchPreviewQr = async (val: string | number | boolean | undefined) => {
    if (!previewTarget.value) return
    const nextKind = val === 'qrcode2' ? 'qrcode2' : 'qrcode'
    previewKind.value = nextKind
    await loadPreviewBlob(previewTarget.value, nextKind)
}

const handleDownloadFile = async (row: RefundItem, kind: RefundFileKind) => {
    try {
        const blob = await reqRefundFileBlob(row.id, kind, 'download')
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        const prefix = kind === 'qrcode' ? '收款码1' : kind === 'qrcode2' ? '收款码2' : '退款凭证'
        const safeTitle = (row.article_info || '退款').slice(0, 24).replace(/[\\/:*?"<>|]/g, '_')
        const ext =
            kind === 'qrcode'
                ? row.qrcode_file_ext || 'png'
                : kind === 'qrcode2'
                  ? row.qrcode2_file_ext || 'png'
                  : row.voucher_file_ext || 'png'
        a.href = url
        a.download = `${prefix}_${safeTitle}_${Number(row.refund_amount || 0).toFixed(2)}元.${ext}`
        document.body.appendChild(a)
        a.click()
        document.body.removeChild(a)
        setTimeout(() => URL.revokeObjectURL(url), 1000)
        ElMessage.success('已开始下载')
    } catch (err: any) {
        ElMessage.error(err?.message || '下载失败')
    }
}

// ========== 删除 ==========
const handleDelete = async (row: RefundItem) => {
    try {
        await ElMessageBox.confirm(`确定删除文章「${row.article_info}」的退款记录吗？删除后无法恢复。`, '删除确认', {
            confirmButtonText: '确定删除',
            cancelButtonText: '取消',
            type: 'warning',
        })
        const res = await reqDeleteRefund(row.id)
        if (res.code === 200) {
            ElMessage.success('删除成功')
            fetchList()
        } else {
            ElMessage.error(res.msg || '删除失败')
        }
    } catch {
        // cancelled
    }
}

onMounted(() => {
    fetchList()
})

onBeforeUnmount(() => {
    cleanupQrcodeLocalPreview()
    cleanupVoucherDialogUrls()
    revokePreviewUrl()
})
</script>

<style scoped lang="scss">
.refund-page {
    display: flex;
    flex-direction: column;
    gap: 16px;
}

.summary-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;

    .summary-card {
        background: #ffffff;
        border: 1px solid #e2e8f0;
        border-radius: 12px;
        padding: 16px 18px;
        display: flex;
        align-items: center;
        gap: 14px;
        transition: all 0.2s ease;

        &.clickable {
            cursor: pointer;

            &:hover {
                border-color: #93c5fd;
                transform: translateY(-1px);
                box-shadow: 0 6px 16px rgba(15, 23, 42, 0.05);
            }

            &.active {
                border-color: #2563eb;
                background: #f8fbff;
            }
        }

        .sum-icon {
            width: 42px;
            height: 42px;
            border-radius: 10px;
            display: flex;
            align-items: center;
            justify-content: center;
            flex-shrink: 0;

            &.amber {
                background: #fffbeb;
                color: #d97706;
            }
            &.emerald {
                background: #ecfdf5;
                color: #059669;
            }
            &.rose {
                background: #fff1f2;
                color: #e11d48;
            }
            &.indigo {
                background: #eef2ff;
                color: #4f46e5;
            }
        }

        .sum-body {
            display: flex;
            flex-direction: column;
            gap: 2px;

            .sum-label {
                font-size: 12px;
                color: #64748b;
                font-weight: 500;
            }

            .sum-val-row {
                display: flex;
                align-items: baseline;
                gap: 3px;

                .sum-currency {
                    font-size: 14px;
                    font-weight: 600;
                    color: #334155;
                }

                .sum-val {
                    font-size: 20px;
                    font-weight: 700;
                    color: #0f172a;
                    font-variant-numeric: tabular-nums;
                }

                .sum-unit {
                    font-size: 12px;
                    color: #64748b;
                }
            }
        }
    }
}

@media (max-width: 960px) {
    .summary-grid {
        grid-template-columns: repeat(2, minmax(0, 1fr));
    }
}

.main-card {
    border-radius: 12px;
    border: 1px solid #e2e8f0;

    :deep(.el-card__body) {
        padding: 18px;
    }
}

.toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    padding-bottom: 16px;
    margin-bottom: 16px;
    border-bottom: 1px solid #f1f5f9;

    .toolbar-filters {
        display: flex;
        align-items: center;
        gap: 10px;
        flex-wrap: wrap;
        flex: 1;

        .filter-input-lg {
            width: 245px;
        }
        .filter-input-sm {
            width: 125px;
        }
        .filter-select {
            width: 120px;
        }
        .filter-daterange,
        :deep(.el-date-editor.filter-daterange) {
            flex: 0 0 240px;
            width: 240px;
            max-width: 240px;
        }
    }
}

.table-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 14px;

    .toolbar-left {
        display: flex;
        align-items: center;
        gap: 10px;

        .table-title {
            margin: 0;
            font-size: 15px;
            font-weight: 700;
            color: #0f172a;
            letter-spacing: -0.01em;
        }

        .total-pill {
            display: inline-flex;
            align-items: center;
            gap: 4px;
            padding: 2px 10px;
            border-radius: 999px;
            background: #f1f5f9;
            border: 1px solid #e2e8f0;
            font-size: 12px;
            color: #64748b;

            strong {
                color: #2563eb;
                font-weight: 700;
                font-variant-numeric: tabular-nums;
            }
        }
    }
}

.table-container {
    width: 100%;
    background: #fff;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    overflow: hidden;

    :deep(.el-table) {
        --el-table-border-color: #f1f5f9;
        --el-table-header-bg-color: #f8fafc;
        --el-table-row-hover-bg-color: #f1f5f9;

        th.el-table__cell {
            background-color: #f8fafc !important;
            color: #475569;
            font-weight: 600;
            font-size: 12.5px;
            height: 44px;
            border-bottom: 1px solid #e2e8f0;
        }

        td.el-table__cell {
            padding: 11px 0;
            border-bottom: 1px solid #f1f5f9;
        }

        &::before {
            display: none;
        }
    }
}

.journal-title-cell {
    display: flex;
    flex-direction: column;
    gap: 5px;
    padding: 2px 0;

    .journal-link {
        color: #1e293b;
        font-weight: 600;
        font-size: 13.5px;
        cursor: pointer;
        transition: color 0.15s ease;
        width: fit-content;
        max-width: 100%;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;

        &:hover {
            color: #2563eb;
            text-decoration: underline;
            text-underline-offset: 3px;
        }
    }

    .journal-meta-badges {
        display: flex;
        flex-wrap: wrap;
        gap: 4px;
    }
}

.mini-badge {
    display: inline-flex;
    align-items: center;
    height: 18px;
    padding: 0 6px;
    border-radius: 4px;
    font-size: 11px;
    font-weight: 500;
    line-height: 1;

    &.amber-special {
        background: #fef3c7;
        color: #b45309;
        border: 1px solid #fcd34d;
        font-weight: 600;
    }
    &.emerald {
        background: #ecfdf5;
        color: #059669;
        border: 1px solid #a7f3d0;
    }
    &.sky {
        background: #f0f9ff;
        color: #0284c7;
        border: 1px solid #bae6fd;
    }
    &.slate {
        background: #f8fafc;
        color: #64748b;
        border: 1px solid #e2e8f0;
    }
}

.account-cell {
    display: flex;
    flex-direction: column;
    gap: 3px;

    .payee-line {
        font-size: 12px;
        font-weight: 600;
        color: #334155;
    }

    .account-line {
        display: inline-flex;
        align-items: center;
        gap: 6px;
        flex-wrap: wrap;
    }

    .mini-copy-icon {
        color: #94a3b8;
        cursor: pointer;
        flex-shrink: 0;
        transition: color 0.15s ease;

        &:hover {
            color: #2563eb;
        }
    }

    .qr-inline-btn {
        display: inline-flex;
        align-items: center;
        gap: 3px;
        padding: 1px 7px;
        border-radius: 4px;
        border: 1px solid #bae6fd;
        background: #f0f9ff;
        color: #0284c7;
        font-size: 11px;
        font-weight: 500;
        cursor: pointer;
        transition: all 0.15s ease;

        &:hover {
            background: #0284c7;
            border-color: #0284c7;
            color: #ffffff;
        }
    }
}

.content-text {
    color: #334155;
    font-size: 13px;
}

.submitter-chip {
    display: inline-block;
    padding: 2px 8px;
    border-radius: 6px;
    background: #f8fafc;
    color: #334155;
    font-size: 12.5px;
    font-weight: 500;
}

.mono-text {
    font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
    font-size: 12.5px;
    color: #334155;
}

.price-text {
    color: #0f172a;
    font-weight: 700;
    font-size: 13.5px;
    font-variant-numeric: tabular-nums;

    .currency {
        font-style: normal;
        font-size: 12px;
        color: #64748b;
        margin-right: 2px;
        font-weight: 500;
    }
}

.time-muted {
    color: #64748b;
    font-size: 12.5px;
    font-variant-numeric: tabular-nums;
}

.empty-dash {
    color: #cbd5e1;
    font-weight: 500;
}

.muted-text {
    color: #94a3b8;
    font-size: 12.5px;
}

.operation-wrapper {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 5px;
}

.action-icon-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border-radius: 7px;
    border: 1px solid #e2e8f0;
    background: #f8fafc;
    font-size: 14px;
    cursor: pointer;
    transition: all 0.16s ease;
    flex-shrink: 0;

    .el-icon {
        font-size: 14px;
    }

    &:hover:not(:disabled) {
        transform: translateY(-1px);
    }

    &:disabled {
        opacity: 0.4;
        cursor: not-allowed;
    }

    &.view {
        color: #475569;
        &:hover:not(:disabled) {
            color: #0f172a;
            background: #f1f5f9;
            border-color: #cbd5e1;
        }
    }
    &.copy {
        color: #0284c7;
        background: #f0f9ff;
        border-color: #bae6fd;
        &:hover:not(:disabled) {
            color: #0369a1;
            background: #e0f2fe;
            border-color: #7dd3fc;
        }
    }
    &.edit {
        color: #2563eb;
        background: #eff6ff;
        border-color: #bfdbfe;
        &:hover:not(:disabled) {
            color: #1d4ed8;
            background: #dbeafe;
            border-color: #93c5fd;
        }
    }
    &.upload {
        color: #059669;
        background: #ecfdf5;
        border-color: #a7f3d0;
        &:hover:not(:disabled) {
            color: #047857;
            background: #d1fae5;
            border-color: #6ee7b7;
        }
    }
    &.reject {
        color: #d97706;
        background: #fffbeb;
        border-color: #fde68a;
        &:hover:not(:disabled) {
            color: #b45309;
            background: #fef3c7;
            border-color: #fcd34d;
        }
    }
    &.download {
        color: #4f46e5;
        background: #eef2ff;
        border-color: #c7d2fe;
        &:hover:not(:disabled) {
            color: #4338ca;
            background: #e0e7ff;
            border-color: #a5b4fc;
        }
    }
    &.delete {
        color: #dc2626;
        background: #fef2f2;
        border-color: #fecaca;
        &:hover:not(:disabled) {
            color: #b91c1c;
            background: #fee2e2;
            border-color: #fca5a5;
        }
    }
}

.status-tag {
    display: inline-flex;
    align-items: center;
    padding: 3px 10px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    line-height: 1.4;

    &.pending {
        background: #fffbeb;
        color: #b45309;
        border: 1px solid #fde68a;
    }
    &.issued {
        background: #ecfdf5;
        color: #047857;
        border: 1px solid #a7f3d0;
    }
    &.rejected {
        background: #fef2f2;
        color: #b91c1c;
        border: 1px solid #fecaca;
    }
}

.pagination-container {
    margin-top: 18px;
    padding-top: 14px;
    border-top: 1px solid #f1f5f9;
    display: flex;
    justify-content: flex-end;
}

.dialog-scroll-body {
    max-height: calc(84vh - 120px);
    overflow-y: auto;
    overflow-x: hidden;
    padding-right: 4px;
}

.refund-form {
    :deep(.el-form-item) {
        margin-bottom: 14px;
    }

    :deep(> .el-form-item:last-child) {
        margin-bottom: 4px;
    }
}

.reject-alert {
    margin-bottom: 14px;
}

.qrcode-upload-box {
    width: 100%;

    .qr-slots-grid {
        display: grid;
        grid-template-columns: repeat(2, minmax(0, 1fr));
        gap: 10px;
    }

    .qr-preview-card {
        position: relative;
        display: flex;
        align-items: center;
        gap: 10px;
        padding: 10px 10px;
        border: 1px solid #e2e8f0;
        border-radius: 8px;
        background: #f8fafc;

        .qr-slot-tag {
            position: absolute;
            top: 4px;
            left: 4px;
            padding: 0 5px;
            border-radius: 4px;
            background: rgba(15, 23, 42, 0.72);
            color: #ffffff;
            font-size: 10px;
            line-height: 16px;
            z-index: 1;
        }

        .qr-thumb {
            width: 64px;
            height: 64px;
            border-radius: 6px;
            border: 1px solid #e2e8f0;
            background: #ffffff;
            flex-shrink: 0;
        }

        .qr-preview-ops {
            display: flex;
            flex-direction: column;
            align-items: flex-start;
            gap: 4px;
            min-width: 0;

            .qr-file-label {
                font-size: 12px;
                color: #334155;
                font-weight: 500;
                word-break: break-all;
                display: -webkit-box;
                -webkit-line-clamp: 2;
                -webkit-box-orient: vertical;
                overflow: hidden;
            }
        }
    }

    .qr-add-more-uploader {
        width: 100%;

        :deep(.el-upload) {
            width: 100%;
            height: 100%;
        }

        :deep(.el-upload-dragger) {
            width: 100%;
            height: 100%;
            min-height: 86px;
            padding: 10px 8px;
            display: flex;
            align-items: center;
            justify-content: center;
            border-radius: 8px;
        }

        .add-more-inner {
            display: flex;
            flex-direction: column;
            align-items: center;
            gap: 4px;
            color: #64748b;
            font-size: 11.5px;
            line-height: 1.4;
            text-align: center;
        }
    }

    .qr-slots-tip {
        margin-top: 6px;
        font-size: 11.5px;
        color: #94a3b8;
        line-height: 1.4;
    }
}

.compact-uploader {
    width: 100%;

    :deep(.el-upload-dragger) {
        padding: 12px 14px;
    }

    :deep(.el-icon--upload) {
        font-size: 32px;
        line-height: 1;
        margin-bottom: 6px;
    }

    :deep(.el-upload__text) {
        font-size: 13px;
        line-height: 1.5;
    }

    :deep(.el-upload__tip) {
        margin-top: 4px;
        line-height: 1.4;
    }
}

.reason-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-top: 8px;

    .reason-chip {
        padding: 2px 9px;
        border-radius: 999px;
        font-size: 11.5px;
        background: #f1f5f9;
        color: #475569;
        cursor: pointer;
        border: 1px solid transparent;
        transition: all 0.15s ease;

        &:hover,
        &.active {
            background: #eff6ff;
            color: #1d4ed8;
            border-color: #bfdbfe;
        }
    }
}

.payout-verify-card {
    display: flex;
    align-items: stretch;
    gap: 16px;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    padding: 14px 16px;
    margin-bottom: 16px;

    .payout-info-col {
        flex: 1;
        display: flex;
        flex-direction: column;
        gap: 8px;
        min-width: 0;

        .payout-amount-banner {
            display: flex;
            align-items: center;
            gap: 8px;
            padding-bottom: 8px;
            border-bottom: 1px dashed #e2e8f0;

            .pa-label {
                font-size: 12px;
                color: #64748b;
            }

            .pa-val {
                font-size: 20px;
                font-weight: 700;
                color: #e11d48;
                font-variant-numeric: tabular-nums;
            }
        }

        .info-line {
            display: flex;
            align-items: center;
            gap: 8px;
            font-size: 13px;

            .k {
                color: #64748b;
                width: 60px;
                flex-shrink: 0;
            }

            .v {
                flex: 1;
                color: #0f172a;
                font-weight: 500;
                word-break: break-all;
            }
        }
    }

    .payout-qr-col {
        width: 156px;
        flex-shrink: 0;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        gap: 6px;
        padding-left: 14px;
        border-left: 1px dashed #cbd5e1;

        &.is-dual {
            width: 248px;
        }

        .payout-qr-list {
            display: flex;
            align-items: center;
            justify-content: center;
            gap: 10px;
        }

        .payout-qr-item {
            display: flex;
            flex-direction: column;
            align-items: center;
            gap: 4px;

            .qr-idx-badge {
                font-size: 11px;
                color: #475569;
                font-weight: 500;
            }
        }

        .payout-qr-img {
            width: 110px;
            height: 110px;
            border-radius: 8px;
            border: 1px solid #e2e8f0;
            background: #ffffff;
        }

        .qr-scan-tip {
            font-size: 11px;
            color: #64748b;
            text-align: center;
        }
    }
}

.voucher-upload-section {
    margin-bottom: 14px;

    .selected-voucher-bar {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 10px 14px;
        border-radius: 8px;
        border: 1px solid #a7f3d0;
        background: #ecfdf5;
    }
}

.upload-extra-form {
    margin-top: 8px;
}

.refund-detail-desc {
    :deep(.el-descriptions__label) {
        width: 112px;
        min-width: 112px;
        white-space: nowrap;
    }
}

.desc-copy-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;

    :deep(.el-button) {
        flex-shrink: 0;
    }
}

.multi-file-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
}

.file-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;

    .file-bar-ops {
        display: flex;
        align-items: center;
        gap: 8px;
    }
}

.file-name-tag {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    color: #1d4ed8;
    font-weight: 500;

    .file-size {
        color: #94a3b8;
        font-size: 12px;
        font-weight: 400;
    }
}

.remark-text {
    white-space: pre-wrap;
    line-height: 1.6;
    color: #334155;
}

.preview-qr-switcher {
    display: flex;
    justify-content: center;
    margin-bottom: 12px;
}

.preview-stage {
    min-height: 60vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #f8fafc;
    border-radius: 8px;
    overflow: hidden;

    .preview-pdf-frame {
        width: 100%;
        height: 68vh;
        border: none;
    }

    .preview-image-wrap {
        width: 100%;
        height: 64vh;
        display: flex;
        align-items: center;
        justify-content: center;
        padding: 16px;
        box-sizing: border-box;
        overflow: hidden;

        .preview-img {
            width: 100%;
            height: 100%;
            display: flex;
            align-items: center;
            justify-content: center;

            :deep(.el-image__inner) {
                max-width: 100%;
                max-height: 100%;
                width: auto;
                height: auto;
                object-fit: contain;
            }
        }
    }
}
</style>
