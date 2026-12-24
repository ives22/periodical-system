<template>
    <div class="invoice-page">
        <!-- 顶部 KPI 汇总统计条 + 右侧公司公账信息卡 -->
        <div class="top-overview-grid">
            <div class="summary-grid">
                <div
                    class="summary-card clickable"
                    :class="{ active: searchForm.status === INVOICE_STATUS_PENDING }"
                    @click="toggleStatusQuickFilter(INVOICE_STATUS_PENDING)"
                >
                    <div class="sum-icon amber">
                        <el-icon :size="18"><Clock /></el-icon>
                    </div>
                    <div class="sum-body">
                        <span class="sum-label">待开票申请</span>
                        <div class="sum-val-row">
                            <span class="sum-val">{{ summary.pending_count }}</span>
                            <span class="sum-unit">单</span>
                        </div>
                    </div>
                </div>

                <div
                    class="summary-card clickable"
                    :class="{ active: searchForm.status === INVOICE_STATUS_ISSUED }"
                    @click="toggleStatusQuickFilter(INVOICE_STATUS_ISSUED)"
                >
                    <div class="sum-icon emerald">
                        <el-icon :size="18"><CircleCheckFilled /></el-icon>
                    </div>
                    <div class="sum-body">
                        <span class="sum-label">已开具发票</span>
                        <div class="sum-val-row">
                            <span class="sum-val">{{ summary.issued_count }}</span>
                            <span class="sum-unit">单</span>
                        </div>
                    </div>
                </div>

                <div class="summary-card">
                    <div class="sum-icon blue">
                        <el-icon :size="18"><Tickets /></el-icon>
                    </div>
                    <div class="sum-body">
                        <span class="sum-label">本月开票总金额（{{ currentMonthLabel }}）</span>
                        <div class="sum-val-row">
                            <span class="sum-currency">¥</span>
                            <span class="sum-val">{{ formatMoney(summary.total_amount) }}</span>
                        </div>
                    </div>
                </div>

                <div class="summary-card">
                    <div class="sum-icon indigo">
                        <el-icon :size="18"><Coin /></el-icon>
                    </div>
                    <div class="sum-body">
                        <span class="sum-label">本月税费总额（{{ currentMonthLabel }}）</span>
                        <div class="sum-val-row">
                            <span class="sum-currency">¥</span>
                            <span class="sum-val">{{ formatMoney(summary.total_tax_amount) }}</span>
                        </div>
                    </div>
                </div>
            </div>

            <!-- 公司开票/公账信息卡 -->
            <div class="company-account-card">
                <div class="account-header">
                    <div class="account-title">
                        <span class="account-dot"></span>
                        <span>公司公账 / 开票收款信息</span>
                    </div>
                    <button type="button" class="copy-all-btn" @click="handleCopyCompanyAccount">
                        <el-icon :size="12"><CopyDocument /></el-icon>
                        <span>一键复制</span>
                    </button>
                </div>
                <div class="account-rows">
                    <div class="account-row">
                        <span class="acc-k">户　名</span>
                        <span class="acc-v">{{ COMPANY_BILLING_INFO.accountName }}</span>
                        <el-icon
                            class="acc-copy"
                            title="复制户名"
                            @click="handleCopyText('户名', COMPANY_BILLING_INFO.accountName)"
                        >
                            <CopyDocument />
                        </el-icon>
                    </div>
                    <div class="account-row">
                        <span class="acc-k">账　号</span>
                        <span class="acc-v mono-text">{{ COMPANY_BILLING_INFO.accountNumber }}</span>
                        <el-icon
                            class="acc-copy"
                            title="复制账号"
                            @click="handleCopyText('账号', COMPANY_BILLING_INFO.accountNumber)"
                        >
                            <CopyDocument />
                        </el-icon>
                    </div>
                    <div class="account-row">
                        <span class="acc-k">开户行</span>
                        <span class="acc-v" :title="COMPANY_BILLING_INFO.bankName">{{ COMPANY_BILLING_INFO.bankName }}</span>
                        <el-icon
                            class="acc-copy"
                            title="复制开户行"
                            @click="handleCopyText('开户行', COMPANY_BILLING_INFO.bankName)"
                        >
                            <CopyDocument />
                        </el-icon>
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
                        placeholder="搜索抬头 / 税号 / 开票内容 / 备注..."
                        clearable
                        prefix-icon="Search"
                        class="filter-input-lg"
                        @keyup.enter="handleSearch"
                        @clear="handleSearch"
                    />
                    <el-select
                        v-model="searchForm.status"
                        placeholder="开票状态"
                        clearable
                        class="filter-select"
                        @change="handleSearch"
                    >
                        <el-option label="待开票" :value="INVOICE_STATUS_PENDING" />
                        <el-option label="已开票" :value="INVOICE_STATUS_ISSUED" />
                        <el-option label="已驳回" :value="INVOICE_STATUS_REJECTED" />
                    </el-select>
                    <el-select
                        v-model="searchForm.invoice_type"
                        placeholder="发票类型"
                        clearable
                        class="filter-select"
                        @change="handleSearch"
                    >
                        <el-option label="电子普票" value="normal" />
                        <el-option label="电子专票" value="special" />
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

            <!-- 开票注意事项说明 -->
            <div class="invoice-notice-bar">
                <el-icon class="notice-icon" :size="16"><WarningFilled /></el-icon>
                <span class="notice-label">注意事项：</span>
                <span class="notice-text">发票开出后无法更改，如需注销不退税费，开之前再三说清楚！</span>
            </div>

            <!-- 表格工具栏（与期刊管理页面保持一致） -->
            <div class="table-toolbar">
                <div class="toolbar-left">
                    <h3 class="table-title">发票申请列表</h3>
                    <span class="total-pill">共 <strong>{{ total }}</strong> 条记录</span>
                </div>
                <div class="toolbar-right" v-if="userStore.hasPermission('invoice:create')">
                    <el-button type="primary" :icon="Plus" @click="openCreateDialog">
                        新增开票申请
                    </el-button>
                </div>
            </div>

            <!-- 发票列表表格（样式与期刊管理保持一致） -->
            <div class="table-container">
                <el-table
                    v-loading="loading"
                    :data="tableData"
                    stripe
                    style="width: 100%"
                    empty-text="暂无开票记录"
                >
                    <el-table-column label="发票抬头" min-width="220" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div class="journal-title-cell">
                                <span class="journal-link" @click="openDetailDialog(row)">
                                    {{ row.title }}
                                </span>
                                <div class="journal-meta-badges">
                                    <span class="mini-badge" :class="row.invoice_type === 'special' ? 'amber-special' : 'sky'">
                                        {{ row.invoice_type === 'special' ? '电子专票' : '电子普票' }}
                                    </span>
                                    <span v-if="row.has_file" class="mini-badge emerald">
                                        已传 {{ (row.file_ext || '文件').toUpperCase() }}
                                    </span>
                                </div>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="税号" min-width="180" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div v-if="row.tax_number" class="copyable-cell">
                                <span class="mono-text">{{ row.tax_number }}</span>
                                <el-tooltip content="复制税号" placement="top" :show-after="300">
                                    <el-icon class="mini-copy-icon" @click="handleCopyText('税号', row.tax_number)">
                                        <CopyDocument />
                                    </el-icon>
                                </el-tooltip>
                            </div>
                            <span v-else class="empty-dash">-</span>
                        </template>
                    </el-table-column>

                    <el-table-column prop="content" label="开票内容" min-width="160" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.content" class="content-text">{{ row.content }}</span>
                            <span v-else class="empty-dash">-</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="开票金额" width="125" align="right">
                        <template #default="{ row }">
                            <span class="price-text">
                                <em class="currency">¥</em>{{ formatMoney(row.amount) }}
                            </span>
                        </template>
                    </el-table-column>

                    <el-table-column label="税费" width="110" align="right">
                        <template #default="{ row }">
                            <span class="tax-text">
                                <em class="currency">¥</em>{{ formatMoney(row.tax_amount) }}
                            </span>
                        </template>
                    </el-table-column>

                    <el-table-column label="开票状态" width="110" align="center">
                        <template #default="{ row }">
                            <el-tooltip
                                v-if="row.status === INVOICE_STATUS_REJECTED && row.reject_reason"
                                :content="`驳回原因：${row.reject_reason}`"
                                placement="top"
                            >
                                <span class="status-tag rejected">已驳回</span>
                            </el-tooltip>
                            <span v-else-if="row.status === INVOICE_STATUS_ISSUED" class="status-tag issued">已开票</span>
                            <span v-else class="status-tag pending">待开票</span>
                        </template>
                    </el-table-column>

                    <el-table-column prop="submitter_name" label="提交人" width="100" align="center" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span class="submitter-chip">{{ row.submitter_name || '-' }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="创建时间" width="155" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span class="time-muted">{{ formatTime(row.created_at) }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="开票时间" width="155" show-overflow-tooltip>
                        <template #default="{ row }">
                            <span v-if="row.issued_at" class="time-muted">{{ formatTime(row.issued_at) }}</span>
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

                                <el-tooltip v-if="canEditRow(row)" content="编辑开票信息" placement="top" :show-after="300">
                                    <button type="button" class="action-icon-btn edit" @click="openEditDialog(row)">
                                        <el-icon><Edit /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canUpload"
                                    :content="row.has_file ? '重新上传发票' : '上传发票并开票'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button type="button" class="action-icon-btn upload" @click="openUploadDialog(row)">
                                        <el-icon><Upload /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canUpload && row.status === INVOICE_STATUS_PENDING"
                                    content="驳回开票申请"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button type="button" class="action-icon-btn reject" @click="openRejectDialog(row)">
                                        <el-icon><CircleClose /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canDownload"
                                    :content="row.has_file ? '在线预览发票' : '暂未上传发票'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn copy"
                                        :disabled="!row.has_file"
                                        @click="handlePreviewFile(row)"
                                    >
                                        <el-icon><ZoomIn /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canDownload"
                                    :content="row.has_file ? '下载发票文件' : '暂未上传发票'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn download"
                                        :disabled="!row.has_file"
                                        @click="handleDownloadFile(row)"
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

        <!-- 1. 新增 / 编辑开票申请弹窗 -->
        <el-dialog
            v-model="formDialogVisible"
            :title="editingId ? '编辑开票信息' : '新增开票申请'"
            width="580px"
            destroy-on-close
        >
            <el-alert
                v-if="editingRow && editingRow.status === INVOICE_STATUS_REJECTED && editingRow.reject_reason"
                type="error"
                :closable="false"
                show-icon
                class="reject-alert"
                :title="`财务驳回原因：${editingRow.reject_reason}`"
                description="请核对并修改以下信息，保存后将自动重新提交至「待开票」队列。"
            />

            <el-form
                ref="invoiceFormRef"
                :model="invoiceForm"
                :rules="invoiceRules"
                label-width="96px"
                class="invoice-form"
            >
                <el-form-item label="发票类型" prop="invoice_type">
                    <el-radio-group v-model="invoiceForm.invoice_type">
                        <el-radio-button value="normal">电子普票</el-radio-button>
                        <el-radio-button value="special">电子专票</el-radio-button>
                    </el-radio-group>
                </el-form-item>

                <el-form-item label="发票抬头" prop="title">
                    <el-input v-model="invoiceForm.title" placeholder="请输入企业/单位或个人抬头" maxlength="200" />
                </el-form-item>

                <el-form-item label="纳税人税号" prop="tax_number">
                    <el-input
                        v-model="invoiceForm.tax_number"
                        :placeholder="
                            invoiceForm.invoice_type === 'special'
                                ? '专票必填：请输入纳税人识别号'
                                : '企业/单位请填写税号，个人抬头可留空'
                        "
                        maxlength="64"
                    />
                </el-form-item>

                <el-form-item label="开票内容" prop="content">
                    <el-input
                        v-model="invoiceForm.content"
                        placeholder="如：版面费、技术服务费、咨询服务费、期刊订阅费等"
                        maxlength="500"
                    />
                </el-form-item>

                <el-row :gutter="16">
                    <el-col :span="12">
                        <el-form-item label="开票金额" prop="amount">
                            <el-input-number
                                v-model="invoiceForm.amount"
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
                        <el-form-item label="税费金额" prop="tax_amount">
                            <el-input-number
                                v-model="invoiceForm.tax_amount"
                                :min="0"
                                :max="99999999"
                                :precision="2"
                                :step="10"
                                controls-position="right"
                                style="width: 100%"
                            />
                        </el-form-item>
                    </el-col>
                </el-row>

                <el-form-item label="备注说明" prop="remark">
                    <el-input
                        v-model="invoiceForm.remark"
                        type="textarea"
                        :rows="3"
                        placeholder="选填：关联期刊名称、专票开户行及账号/地址电话、客户邮箱等"
                    />
                </el-form-item>
            </el-form>

            <template #footer>
                <el-button @click="formDialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="submitting" @click="handleSubmitForm">
                    {{ editingId ? '保存修改' : '提交申请' }}
                </el-button>
            </template>
        </el-dialog>

        <!-- 2. 财务开票上传弹窗（角色 B） -->
        <el-dialog
            v-model="uploadDialogVisible"
            :title="uploadTarget?.has_file ? '重新上传发票文件' : '上传已开具发票'"
            width="600px"
            destroy-on-close
        >
            <div v-if="uploadTarget" class="upload-dialog-body">
                <!-- 开票要素核对卡片（支持一键复制进税控软件） -->
                <div class="copy-info-card">
                    <div class="card-tip">开票要素核对（点击右侧图标可一键复制）</div>
                    <div class="info-grid">
                        <div class="info-item full">
                            <span class="k">发票抬头</span>
                            <span class="v">{{ uploadTarget.title }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('发票抬头', uploadTarget.title)">
                                复制
                            </el-button>
                        </div>
                        <div class="info-item full">
                            <span class="k">纳税人税号</span>
                            <span class="v mono-text">{{ uploadTarget.tax_number || '未填写' }}</span>
                            <el-button
                                v-if="uploadTarget.tax_number"
                                link
                                type="primary"
                                size="small"
                                @click="handleCopyText('税号', uploadTarget.tax_number)"
                            >
                                复制
                            </el-button>
                        </div>
                        <div class="info-item full">
                            <span class="k">开票内容</span>
                            <span class="v">{{ uploadTarget.content }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('开票内容', uploadTarget.content)">
                                复制
                            </el-button>
                        </div>
                        <div class="info-item">
                            <span class="k">开票金额</span>
                            <span class="v money-val">¥{{ formatMoney(uploadTarget.amount) }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('金额', String(uploadTarget.amount))">
                                复制
                            </el-button>
                        </div>
                        <div class="info-item">
                            <span class="k">税费</span>
                            <span class="v">¥{{ formatMoney(uploadTarget.tax_amount) }}</span>
                        </div>
                    </div>
                </div>

                <!-- 文件选择拖拽区 -->
                <el-upload
                    ref="uploadRef"
                    drag
                    action="#"
                    :auto-upload="false"
                    :limit="1"
                    accept=".pdf,.png,.jpg,.jpeg,.webp,.ofd"
                    :on-change="handleFileChange"
                    :on-remove="handleFileRemove"
                    :on-exceed="handleFileExceed"
                    class="invoice-uploader"
                >
                    <el-icon class="el-icon--upload"><UploadFilled /></el-icon>
                    <div class="el-upload__text">
                        将发票文件拖到此处，或 <em>点击选择文件</em>
                    </div>
                    <template #tip>
                        <div class="el-upload__tip">
                            支持 PDF / PNG / JPG / WEBP / OFD 格式，单个文件不超过 20MB；上传后自动流转为「已开票」状态。
                        </div>
                    </template>
                </el-upload>

                <el-form label-width="86px" class="upload-extra-form">
                    <el-form-item label="开票时间">
                        <el-date-picker
                            v-model="uploadForm.issued_at"
                            type="datetime"
                            value-format="YYYY-MM-DD HH:mm:ss"
                            placeholder="默认取当前提交时间"
                            style="width: 100%"
                        />
                    </el-form-item>
                    <el-form-item label="补充备注">
                        <el-input
                            v-model="uploadForm.remark"
                            type="textarea"
                            :rows="2"
                            placeholder="可补充或更新开票备注信息"
                        />
                    </el-form-item>
                </el-form>
            </div>

            <template #footer>
                <el-button @click="uploadDialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="uploading" @click="handleConfirmUpload">
                    确认上传并标记已开票
                </el-button>
            </template>
        </el-dialog>

        <!-- 3. 驳回原因弹窗 -->
        <el-dialog v-model="rejectDialogVisible" title="驳回开票申请" width="460px" destroy-on-close>
            <el-form label-position="top">
                <el-form-item label="驳回原因（必填，提交人修正后可重新提交）">
                    <el-input
                        v-model="rejectReason"
                        type="textarea"
                        :rows="3"
                        maxlength="500"
                        show-word-limit
                        placeholder="例如：税号位数不正确，请核对后重新提交"
                    />
                </el-form-item>
            </el-form>
            <template #footer>
                <el-button @click="rejectDialogVisible = false">取消</el-button>
                <el-button type="warning" :loading="rejecting" @click="handleConfirmReject">确认驳回</el-button>
            </template>
        </el-dialog>

        <!-- 4. 详情弹窗 -->
        <el-dialog v-model="detailDialogVisible" title="发票申请详情" width="660px" destroy-on-close>
            <div v-if="detailData" class="detail-body">
                <el-alert
                    v-if="detailData.status === INVOICE_STATUS_REJECTED && detailData.reject_reason"
                    type="error"
                    :closable="false"
                    show-icon
                    class="reject-alert"
                    :title="`驳回原因：${detailData.reject_reason}`"
                />

                <el-descriptions :column="2" border class="detail-desc">
                    <el-descriptions-item label="发票抬头" :span="2">
                        <div class="desc-copy-row">
                            <span>{{ detailData.title }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('发票抬头', detailData.title)">
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="纳税人税号" :span="2">
                        <div class="desc-copy-row">
                            <span class="mono-text">{{ detailData.tax_number || '-' }}</span>
                            <el-button
                                v-if="detailData.tax_number"
                                link
                                type="primary"
                                size="small"
                                @click="handleCopyText('税号', detailData.tax_number)"
                            >
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="发票类型">
                        {{ detailData.invoice_type === 'special' ? '电子专票' : '电子普票' }}
                    </el-descriptions-item>

                    <el-descriptions-item label="开票状态">
                        <span v-if="detailData.status === INVOICE_STATUS_ISSUED" class="status-tag issued">已开票</span>
                        <span v-else-if="detailData.status === INVOICE_STATUS_REJECTED" class="status-tag rejected">已驳回</span>
                        <span v-else class="status-tag pending">待开票</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="开票金额">
                        <span class="money-val">¥{{ formatMoney(detailData.amount) }}</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="税费金额">
                        <span class="tax-val">¥{{ formatMoney(detailData.tax_amount) }}</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="开票内容" :span="2">
                        <div class="desc-copy-row">
                            <span>{{ detailData.content }}</span>
                            <el-button link type="primary" size="small" @click="handleCopyText('开票内容', detailData.content)">
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="提交人">{{ detailData.submitter_name || '-' }}</el-descriptions-item>
                    <el-descriptions-item label="创建时间">{{ formatTime(detailData.created_at) }}</el-descriptions-item>

                    <el-descriptions-item label="开票人">{{ detailData.issuer_name || '-' }}</el-descriptions-item>
                    <el-descriptions-item label="开票时间">
                        {{ detailData.issued_at ? formatTime(detailData.issued_at) : '未开具' }}
                    </el-descriptions-item>

                    <el-descriptions-item label="发票附件" :span="2">
                        <div v-if="detailData.has_file" class="file-bar">
                            <span class="file-name-tag">
                                <el-icon><Document /></el-icon>
                                <span>{{ detailData.file_name || `发票文件.${detailData.file_ext}` }}</span>
                                <span class="file-size">({{ formatFileSize(detailData.file_size) }})</span>
                            </span>
                            <div class="file-bar-ops">
                                <el-button
                                    v-if="canDownload"
                                    type="primary"
                                    size="small"
                                    plain
                                    @click="handlePreviewFile(detailData)"
                                >
                                    在线预览
                                </el-button>
                                <el-button
                                    v-if="canDownload"
                                    type="primary"
                                    size="small"
                                    @click="handleDownloadFile(detailData)"
                                >
                                    下载发票
                                </el-button>
                            </div>
                        </div>
                        <span v-else class="muted-text">尚未上传发票文件</span>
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

        <!-- 5. 在线预览弹窗（支持高清图片与原生 PDF 预览） -->
        <el-dialog
            v-model="previewDialogVisible"
            :title="`发票预览 · ${previewTarget?.title || ''}`"
            width="82%"
            top="5vh"
            class="preview-dialog"
            @closed="revokePreviewUrl"
        >
            <div v-loading="previewLoading" class="preview-stage">
                <template v-if="previewBlobUrl">
                    <iframe
                        v-if="previewKind === 'pdf'"
                        :src="previewBlobUrl"
                        class="preview-pdf-frame"
                        title="发票 PDF 预览"
                    ></iframe>
                    <div v-else-if="previewKind === 'image'" class="preview-image-wrap">
                        <el-image
                            :src="previewBlobUrl"
                            :preview-src-list="[previewBlobUrl]"
                            preview-teleported
                            fit="contain"
                            class="preview-img"
                        />
                    </div>
                    <div v-else class="preview-unsupported">
                        <el-icon :size="36"><Document /></el-icon>
                        <p>当前文件格式（.{{ previewTarget?.file_ext }}）暂不支持浏览器直接预览，请下载后查看。</p>
                        <el-button type="primary" @click="previewTarget && handleDownloadFile(previewTarget)">
                            立即下载原文件
                        </el-button>
                    </div>
                </template>
            </div>

            <template #footer>
                <el-button @click="previewDialogVisible = false">关闭</el-button>
                <el-button
                    v-if="previewTarget"
                    type="primary"
                    @click="handleDownloadFile(previewTarget)"
                >
                    下载发票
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
    Tickets,
    Coin,
    Search,
    Plus,
    CopyDocument,
    UploadFilled,
    Document,
    View,
    Edit,
    Upload,
    CircleClose,
    ZoomIn,
    Download,
    Delete,
    WarningFilled,
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import useUserStore from '@/store/modules/user'
import { copyTextToClipboard } from '@/utils/clipboard'
import {
    INVOICE_STATUS_PENDING,
    INVOICE_STATUS_ISSUED,
    INVOICE_STATUS_REJECTED,
    reqInvoiceList,
    reqCreateInvoice,
    reqUpdateInvoice,
    reqUploadInvoiceFile,
    reqRejectInvoice,
    reqDeleteInvoice,
    reqInvoiceFileBlob,
    type InvoiceItem,
    type InvoiceSummary,
    type SaveInvoicePayload,
} from '@/api/invoice'

defineOptions({
    name: 'InvoiceManage',
})

const userStore = useUserStore()

const canUpload = computed(() => userStore.hasPermission('invoice:upload'))
const canViewAll = computed(() => userStore.hasPermission('invoice:view_all') || canUpload.value)
const canDownload = computed(() => userStore.hasPermission('invoice:download'))

const canEditRow = (row: InvoiceItem) => {
    if (!userStore.hasPermission('invoice:update')) return false
    if (canUpload.value) return true
    return row.status !== INVOICE_STATUS_ISSUED
}

const canDeleteRow = (row: InvoiceItem) => {
    if (!userStore.hasPermission('invoice:delete')) return false
    if (canUpload.value) return true
    return row.status !== INVOICE_STATUS_ISSUED
}

const loading = ref(false)
const tableData = ref<InvoiceItem[]>([])
const total = ref(0)
const summary = reactive<InvoiceSummary>({
    pending_count: 0,
    issued_count: 0,
    rejected_count: 0,
    total_amount: 0,
    total_tax_amount: 0,
})

const createdDateRange = ref<[string, string] | null>(null)
const searchForm = reactive({
    page_number: 1,
    page_size: 15,
    keyword: '',
    status: null as number | null,
    invoice_type: '',
    submitter_name: '',
})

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

const fetchList = async () => {
    loading.value = true
    try {
        const res = await reqInvoiceList({
            page_number: searchForm.page_number,
            page_size: searchForm.page_size,
            keyword: searchForm.keyword.trim() || undefined,
            status: searchForm.status,
            invoice_type: searchForm.invoice_type || undefined,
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
    searchForm.invoice_type = ''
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

const COMPANY_BILLING_INFO = {
    accountName: '成都聚研齐贤文化传播有限公司',
    accountNumber: '51050110834500000093',
    bankName: '建设银行天仁路支行105651005608中国建设银行成都第8支行',
}

const currentMonthLabel = `${dayjs().month() + 1}月`

const handleCopyCompanyAccount = async () => {
    const fullText = [
        `户名：${COMPANY_BILLING_INFO.accountName}`,
        `帐号：${COMPANY_BILLING_INFO.accountNumber}`,
        `开户行：${COMPANY_BILLING_INFO.bankName}`,
    ].join('\n')
    const ok = await copyTextToClipboard(fullText)
    if (ok) {
        ElMessage.success('已复制公司公账收款信息')
    } else {
        ElMessage.error('复制失败')
    }
}

// ========== 新增 / 编辑 ==========
const formDialogVisible = ref(false)
const submitting = ref(false)
const editingId = ref<number | null>(null)
const editingRow = ref<InvoiceItem | null>(null)
const invoiceFormRef = ref<FormInstance>()

const invoiceForm = reactive<SaveInvoicePayload>({
    title: '',
    tax_number: '',
    invoice_type: 'normal',
    content: '',
    amount: 0,
    tax_amount: 0,
    remark: '',
})

const invoiceRules: FormRules = {
    title: [{ required: true, message: '请输入发票抬头', trigger: 'blur' }],
    tax_number: [
        {
            validator: (_rule, value, callback) => {
                if (invoiceForm.invoice_type === 'special' && !String(value || '').trim()) {
                    callback(new Error('开具电子专票必须填写纳税人识别号（税号）'))
                } else {
                    callback()
                }
            },
            trigger: 'blur',
        },
    ],
    content: [{ required: true, message: '请输入开票内容', trigger: 'blur' }],
    amount: [
        {
            required: true,
            validator: (_rule, value, callback) => {
                if (!value || Number(value) <= 0) {
                    callback(new Error('开票金额必须大于 0'))
                } else {
                    callback()
                }
            },
            trigger: 'change',
        },
    ],
}

const openCreateDialog = () => {
    editingId.value = null
    editingRow.value = null
    Object.assign(invoiceForm, {
        title: '',
        tax_number: '',
        invoice_type: 'normal',
        content: '',
        amount: 0,
        tax_amount: 0,
        remark: '',
    })
    formDialogVisible.value = true
}

const openEditDialog = (row: InvoiceItem) => {
    editingId.value = row.id
    editingRow.value = row
    Object.assign(invoiceForm, {
        title: row.title,
        tax_number: row.tax_number,
        invoice_type: row.invoice_type || 'normal',
        content: row.content,
        amount: Number(row.amount || 0),
        tax_amount: Number(row.tax_amount || 0),
        remark: row.remark || '',
    })
    formDialogVisible.value = true
}

const handleSubmitForm = async () => {
    if (!invoiceFormRef.value) return
    try {
        await invoiceFormRef.value.validate()
    } catch {
        return
    }

    submitting.value = true
    try {
        const payload: SaveInvoicePayload = {
            title: invoiceForm.title.trim(),
            tax_number: invoiceForm.tax_number.trim(),
            invoice_type: invoiceForm.invoice_type,
            content: invoiceForm.content.trim(),
            amount: Number(invoiceForm.amount || 0),
            tax_amount: Number(invoiceForm.tax_amount || 0),
            remark: invoiceForm.remark.trim(),
        }
        const res = editingId.value
            ? await reqUpdateInvoice(editingId.value, payload)
            : await reqCreateInvoice(payload)
        if (res.code === 200) {
            ElMessage.success(editingId.value ? '开票信息已更新' : '开票申请已提交')
            formDialogVisible.value = false
            fetchList()
        } else {
            ElMessage.error(res.msg || '操作失败')
        }
    } finally {
        submitting.value = false
    }
}

// ========== 财务上传发票 ==========
const uploadDialogVisible = ref(false)
const uploading = ref(false)
const uploadTarget = ref<InvoiceItem | null>(null)
const selectedFile = ref<File | null>(null)
const uploadRef = ref<any>(null)
const uploadForm = reactive({
    issued_at: '',
    remark: '',
})

const openUploadDialog = (row: InvoiceItem) => {
    uploadTarget.value = row
    selectedFile.value = null
    uploadForm.issued_at = row.issued_at
        ? dayjs(row.issued_at * 1000).format('YYYY-MM-DD HH:mm:ss')
        : dayjs().format('YYYY-MM-DD HH:mm:ss')
    uploadForm.remark = row.remark || ''
    uploadDialogVisible.value = true
}

const handleFileChange = (file: UploadFile) => {
    if (!file.raw) return
    if (file.raw.size > 20 * 1024 * 1024) {
        ElMessage.error('单个文件大小不能超过 20MB')
        uploadRef.value?.clearFiles()
        selectedFile.value = null
        return
    }
    selectedFile.value = file.raw
}

const handleFileRemove = () => {
    selectedFile.value = null
}

const handleFileExceed = (files: File[]) => {
    uploadRef.value?.clearFiles()
    if (files.length > 0) {
        selectedFile.value = files[0]
        uploadRef.value?.handleStart(files[0])
    }
}

const handleConfirmUpload = async () => {
    if (!uploadTarget.value) return
    if (!selectedFile.value) {
        ElMessage.warning('请先选择要上传的发票文件（图片或 PDF）')
        return
    }
    uploading.value = true
    try {
        const issuedTs = uploadForm.issued_at ? dayjs(uploadForm.issued_at).unix() : undefined
        const res = await reqUploadInvoiceFile(uploadTarget.value.id, selectedFile.value, {
            issued_at: issuedTs,
            remark: uploadForm.remark,
        })
        if (res.code === 200) {
            ElMessage.success('发票上传成功，状态已更新为「已开票」')
            uploadDialogVisible.value = false
            fetchList()
        } else {
            ElMessage.error(res.msg || '上传失败')
        }
    } finally {
        uploading.value = false
    }
}

// ========== 驳回 ==========
const rejectDialogVisible = ref(false)
const rejecting = ref(false)
const rejectTarget = ref<InvoiceItem | null>(null)
const rejectReason = ref('')

const openRejectDialog = (row: InvoiceItem) => {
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
        const res = await reqRejectInvoice(rejectTarget.value.id, rejectReason.value.trim())
        if (res.code === 200) {
            ElMessage.success('已驳回该开票申请')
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
const detailData = ref<InvoiceItem | null>(null)

const openDetailDialog = (row: InvoiceItem) => {
    detailData.value = row
    detailDialogVisible.value = true
}

// ========== 预览与下载 ==========
const previewDialogVisible = ref(false)
const previewLoading = ref(false)
const previewTarget = ref<InvoiceItem | null>(null)
const previewBlobUrl = ref('')

const previewKind = computed<'pdf' | 'image' | 'other'>(() => {
    const ext = (previewTarget.value?.file_ext || '').toLowerCase()
    if (ext === 'pdf') return 'pdf'
    if (['png', 'jpg', 'jpeg', 'webp'].includes(ext)) return 'image'
    return 'other'
})

const revokePreviewUrl = () => {
    if (previewBlobUrl.value) {
        URL.revokeObjectURL(previewBlobUrl.value)
        previewBlobUrl.value = ''
    }
}

const handlePreviewFile = async (row: InvoiceItem) => {
    if (!row.has_file) {
        ElMessage.warning('尚未上传发票文件')
        return
    }
    revokePreviewUrl()
    previewTarget.value = row
    previewDialogVisible.value = true
    previewLoading.value = true
    try {
        const blob = await reqInvoiceFileBlob(row.id, 'preview')
        previewBlobUrl.value = URL.createObjectURL(blob)
    } catch (err: any) {
        ElMessage.error(err?.message || '预览加载失败')
        previewDialogVisible.value = false
    } finally {
        previewLoading.value = false
    }
}

const handleDownloadFile = async (row: InvoiceItem) => {
    if (!row.has_file) {
        ElMessage.warning('尚未上传发票文件')
        return
    }
    try {
        const blob = await reqInvoiceFileBlob(row.id, 'download')
        const url = URL.createObjectURL(blob)
        const a = document.createElement('a')
        const safeTitle = (row.title || '发票').replace(/[\\/:*?"<>|]/g, '_')
        const ext = row.file_ext || 'pdf'
        a.href = url
        a.download = `发票_${safeTitle}_${Number(row.amount || 0).toFixed(2)}元.${ext}`
        document.body.appendChild(a)
        a.click()
        document.body.removeChild(a)
        setTimeout(() => URL.revokeObjectURL(url), 1000)
        ElMessage.success('已开始下载发票')
    } catch (err: any) {
        ElMessage.error(err?.message || '下载失败')
    }
}

// ========== 删除 ==========
const handleDelete = async (row: InvoiceItem) => {
    try {
        await ElMessageBox.confirm(`确定删除抬头为「${row.title}」的开票记录吗？删除后无法恢复。`, '删除确认', {
            confirmButtonText: '确定删除',
            cancelButtonText: '取消',
            type: 'warning',
        })
        const res = await reqDeleteInvoice(row.id)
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
    revokePreviewUrl()
})
</script>

<style scoped lang="scss">
.invoice-page {
    display: flex;
    flex-direction: column;
    gap: 16px;
}

.top-overview-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.45fr) minmax(420px, 1fr);
    gap: 14px;
    align-items: stretch;
}

.summary-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 12px;

    .summary-card {
        background: #ffffff;
        border: 1px solid #e2e8f0;
        border-radius: 12px;
        padding: 14px 15px;
        display: flex;
        align-items: center;
        gap: 12px;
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
            width: 40px;
            height: 40px;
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
            &.blue {
                background: #eff6ff;
                color: #2563eb;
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
            min-width: 0;

            .sum-label {
                font-size: 12px;
                color: #64748b;
                font-weight: 500;
                white-space: nowrap;
            }

            .sum-val-row {
                display: flex;
                align-items: baseline;
                gap: 3px;

                .sum-currency {
                    font-size: 13px;
                    font-weight: 600;
                    color: #334155;
                }

                .sum-val {
                    font-size: 18px;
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

.company-account-card {
    background: linear-gradient(135deg, #ffffff 0%, #f8fbff 100%);
    border: 1px solid #dbeafe;
    border-radius: 12px;
    padding: 11px 16px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 6px;

    .account-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 8px;

        .account-title {
            display: inline-flex;
            align-items: center;
            gap: 6px;
            font-size: 12.5px;
            font-weight: 700;
            color: #1e3a8a;

            .account-dot {
                width: 7px;
                height: 7px;
                border-radius: 50%;
                background: #2563eb;
            }
        }

        .copy-all-btn {
            display: inline-flex;
            align-items: center;
            gap: 4px;
            padding: 2px 9px;
            border-radius: 6px;
            border: 1px solid #bfdbfe;
            background: #eff6ff;
            color: #1d4ed8;
            font-size: 11.5px;
            font-weight: 600;
            cursor: pointer;
            transition: all 0.15s ease;

            &:hover {
                background: #2563eb;
                border-color: #2563eb;
                color: #ffffff;
            }
        }
    }

    .account-rows {
        display: flex;
        flex-direction: column;
        gap: 3px;

        .account-row {
            display: flex;
            align-items: center;
            gap: 8px;
            font-size: 12px;
            line-height: 1.45;
            min-width: 0;

            .acc-k {
                color: #64748b;
                font-weight: 500;
                flex-shrink: 0;
                width: 42px;
            }

            .acc-v {
                color: #0f172a;
                font-weight: 500;
                overflow: hidden;
                text-overflow: ellipsis;
                white-space: nowrap;
                flex: 1;
            }

            .acc-copy {
                color: #94a3b8;
                cursor: pointer;
                flex-shrink: 0;
                font-size: 13px;
                transition: color 0.15s ease;

                &:hover {
                    color: #2563eb;
                }
            }
        }
    }
}

@media (max-width: 1440px) {
    .top-overview-grid {
        grid-template-columns: 1fr;
    }
}

@media (max-width: 900px) {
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
            width: 240px;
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

.invoice-notice-bar {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 9px 14px;
    margin-bottom: 14px;
    background: #fffbeb;
    border: 1px solid #fde68a;
    border-radius: 8px;
    font-size: 13px;
    line-height: 1.5;
    color: #92400e;

    .notice-icon {
        color: #d97706;
        flex-shrink: 0;
    }

    .notice-label {
        font-weight: 700;
        flex-shrink: 0;
    }

    .notice-text {
        font-weight: 500;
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

/* 与期刊管理页完全一致的表格排版样式 */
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
        font-size: 14px;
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
        }
    }
}

.copyable-cell {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    max-width: 100%;

    .mini-copy-icon {
        color: #94a3b8;
        cursor: pointer;
        flex-shrink: 0;
        transition: color 0.15s ease;

        &:hover {
            color: #2563eb;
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

.tax-text {
    color: #475569;
    font-weight: 500;
    font-size: 13px;
    font-variant-numeric: tabular-nums;

    .currency {
        font-style: normal;
        font-size: 11.5px;
        color: #94a3b8;
        margin-right: 2px;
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

.reject-alert {
    margin-bottom: 16px;
}

.copy-info-card {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    padding: 12px 14px;
    margin-bottom: 16px;

    .card-tip {
        font-size: 12px;
        font-weight: 600;
        color: #475569;
        margin-bottom: 10px;
    }

    .info-grid {
        display: grid;
        grid-template-columns: 1fr 1fr;
        gap: 8px 14px;

        .info-item {
            display: flex;
            align-items: center;
            gap: 8px;
            font-size: 13px;

            &.full {
                grid-column: 1 / -1;
            }

            .k {
                color: #64748b;
                width: 70px;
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
}

.invoice-uploader {
    margin-bottom: 14px;

    :deep(.el-upload-dragger) {
        padding: 22px 16px;
    }
}

.upload-extra-form {
    margin-top: 8px;
}

.desc-copy-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
}

.file-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;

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

    .file-bar-ops {
        display: flex;
        align-items: center;
        gap: 8px;
    }
}

.remark-text {
    white-space: pre-wrap;
    line-height: 1.6;
    color: #334155;
}

.preview-stage {
    min-height: 64vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: #f8fafc;
    border-radius: 8px;
    overflow: hidden;

    .preview-pdf-frame {
        width: 100%;
        height: 70vh;
        border: none;
    }

    .preview-image-wrap {
        width: 100%;
        height: 66vh;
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

    .preview-unsupported {
        text-align: center;
        color: #64748b;
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 12px;
        padding: 40px 20px;
    }
}
</style>
