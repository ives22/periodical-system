<template>
    <div class="claim-page">
        <!-- 顶部 4 格月度财务 KPI 汇总卡（一并计入领款、转刊差额与撤稿冲减，严格满足 净成交 − 净成本 = 净利润） -->
        <el-row :gutter="16" class="summary-row">
            <el-col :xs="24" :sm="12" :md="6">
                <div class="stat-card">
                    <div class="stat-icon blue">
                        <el-icon :size="20"><Document /></el-icon>
                    </div>
                    <div class="stat-body">
                        <span class="stat-label">{{ summaryMonthLabel }}流水笔数</span>
                        <div class="stat-val-row">
                            <span class="stat-val">{{ summary.total_count }}</span>
                            <span class="stat-unit">笔</span>
                        </div>
                        <span class="stat-sub">
                            领款 {{ summary.claim_count }} · 转刊 {{ summary.transfer_count }} · 撤稿 {{ summary.withdraw_count }}
                        </span>
                    </div>
                </div>
            </el-col>

            <el-col :xs="24" :sm="12" :md="6">
                <div class="stat-card">
                    <div class="stat-icon indigo">
                        <el-icon :size="20"><Money /></el-icon>
                    </div>
                    <div class="stat-body">
                        <span class="stat-label">{{ summaryMonthLabel }}净成交总额</span>
                        <div class="stat-val-row">
                            <span class="stat-val" :class="{ 'is-negative': summary.net_deal_amount < 0 }">
                                {{ formatSignedMoney(summary.net_deal_amount, false) }}
                            </span>
                        </div>
                        <span class="stat-sub">含领款成交、转刊差价与撤稿退款冲减</span>
                    </div>
                </div>
            </el-col>

            <el-col :xs="24" :sm="12" :md="6">
                <div class="stat-card">
                    <div class="stat-icon amber">
                        <el-icon :size="20"><Coin /></el-icon>
                    </div>
                    <div class="stat-body">
                        <span class="stat-label">{{ summaryMonthLabel }}净成本总额</span>
                        <div class="stat-val-row">
                            <span class="stat-val">{{ formatSignedMoney(summary.net_cost_amount, false) }}</span>
                        </div>
                        <span class="stat-sub">含领款成本、转刊差额与撤稿成本变动</span>
                    </div>
                </div>
            </el-col>

            <el-col :xs="24" :sm="12" :md="6">
                <div class="stat-card profit-highlight" :class="{ 'is-loss': summary.net_profit_amount < 0 }">
                    <div class="stat-icon" :class="summary.net_profit_amount < 0 ? 'rose' : 'emerald'">
                        <el-icon :size="20"><TrendCharts /></el-icon>
                    </div>
                    <div class="stat-body">
                        <span class="stat-label">{{ summaryMonthLabel }}净利润</span>
                        <div class="stat-val-row">
                            <span
                                class="stat-val"
                                :class="summary.net_profit_amount < 0 ? 'profit-neg' : 'profit-pos'"
                            >
                                {{ formatSignedMoney(summary.net_profit_amount, true) }}
                            </span>
                        </div>
                        <span class="stat-sub">
                            已核对 {{ summary.confirmed_count }} / {{ summary.total_count }} 笔
                        </span>
                    </div>
                </div>
            </el-col>
        </el-row>

        <!-- 主业务卡片 -->
        <el-card shadow="never" class="main-card">
            <!-- 筛选栏 -->
            <div class="filter-bar">
                <el-date-picker
                    v-model="searchForm.biz_month"
                    type="month"
                    value-format="YYYY-MM"
                    placeholder="全部月份"
                    clearable
                    class="filter-month"
                    @change="handleSearch"
                />

                <el-input
                    v-model="searchForm.keyword"
                    placeholder="搜索文章信息 / 备注..."
                    clearable
                    class="filter-keyword"
                    @blur="trimSearchFields"
                    @keyup.enter="handleSearch"
                    @clear="handleSearch"
                >
                    <template #prefix>
                        <el-icon><Search /></el-icon>
                    </template>
                </el-input>

                <el-select
                    v-model="searchForm.record_type"
                    placeholder="业务类型"
                    clearable
                    class="filter-select"
                    @change="handleSearch"
                >
                    <el-option label="领款" value="claim" />
                    <el-option label="转刊" value="transfer" />
                    <el-option label="撤稿" value="withdraw" />
                </el-select>

                <el-select
                    v-model="searchForm.confirm_status"
                    placeholder="核对状态"
                    clearable
                    class="filter-select"
                    @change="handleSearch"
                >
                    <el-option label="待核对" :value="0" />
                    <el-option label="已确认" :value="1" />
                </el-select>

                <el-input
                    v-if="canViewAll"
                    v-model="searchForm.submitter_name"
                    placeholder="登记人 / 业务员"
                    clearable
                    class="filter-submitter"
                    @blur="trimSearchFields"
                    @keyup.enter="handleSearch"
                    @clear="handleSearch"
                />

                <el-button type="primary" :icon="Search" @click="handleSearch">查询</el-button>
                <el-button @click="handleReset">重置</el-button>
            </div>

            <!-- 表格工具栏 -->
            <div class="table-toolbar">
                <div class="toolbar-left">
                    <h3 class="table-title">领款流水列表</h3>
                    <span class="total-pill">共 <strong>{{ total }}</strong> 条记录</span>

                    <template v-if="canConfirm && selectedIds.length > 0">
                        <el-button
                            type="success"
                            size="small"
                            plain
                            :loading="batchLoading"
                            @click="handleBatchConfirm(CLAIM_CONFIRM_LOCKED)"
                        >
                            批量确认锁定 ({{ selectedIds.length }})
                        </el-button>
                        <el-button
                            type="warning"
                            size="small"
                            plain
                            :loading="batchLoading"
                            @click="handleBatchConfirm(CLAIM_CONFIRM_PENDING)"
                        >
                            批量取消锁定
                        </el-button>
                    </template>
                </div>

                <div class="toolbar-right">
                    <el-button plain :icon="DataAnalysis" @click="openStatsDialog">
                        按业务员汇总
                    </el-button>
                    <el-button
                        v-if="canExport"
                        plain
                        :icon="Download"
                        :loading="exporting"
                        @click="handleExportCSV"
                    >
                        导出报表
                    </el-button>
                    <el-button
                        v-if="canCreate"
                        plain
                        type="warning"
                        :icon="Switch"
                        @click="openStandaloneChangeDialog"
                    >
                        补录转刊/撤稿
                    </el-button>
                    <el-button
                        v-if="canCreate"
                        type="primary"
                        :icon="Plus"
                        @click="openCreateClaimDialog"
                    >
                        新增领款
                    </el-button>
                </div>
            </div>

            <!-- 领款流水表格（视觉样式与期刊/发票/退款完全对齐） -->
            <div class="table-container">
                <el-table
                    ref="tableRef"
                    v-loading="loading"
                    :data="claimList"
                    stripe
                    style="width: 100%"
                    empty-text="当前筛选条件下暂无领款流水记录"
                    @selection-change="handleSelectionChange"
                >
                    <el-table-column v-if="canConfirm" type="selection" width="44" align="center" />

                    <el-table-column label="类型" width="84" align="center">
                        <template #default="{ row }">
                            <span class="type-pill" :class="row.record_type">
                                {{ typeLabel(row.record_type) }}
                            </span>
                        </template>
                    </el-table-column>

                    <el-table-column prop="article_info" label="文章信息" min-width="250" show-overflow-tooltip>
                        <template #default="{ row }">
                            <div class="title-cell">
                                <span class="title-link" @click="openDetailDialog(row)">
                                    {{ row.article_info }}
                                </span>
                                <div class="meta-badges">
                                    <span v-if="row.record_type !== 'claim' && row.orig_biz_month" class="mini-badge sky">
                                        关联 {{ row.orig_biz_month }} 原单
                                    </span>
                                    <span v-if="row.record_type !== 'claim' && row.parent_id === 0" class="mini-badge slate">
                                        历史补录
                                    </span>
                                    <span v-if="row.record_type !== 'withdraw' && row.latest_status === 'transferred'" class="mini-badge amber">
                                        后续已转刊
                                    </span>
                                    <span v-if="row.record_type !== 'withdraw' && row.latest_status === 'withdrawn'" class="mini-badge rose">
                                        后续已撤稿
                                    </span>
                                    <span v-if="row.is_manual_profit === 1" class="mini-badge purple">
                                        人工微调
                                    </span>
                                </div>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="归属月份" width="110" align="center">
                        <template #default="{ row }">
                            <div class="month-cell">
                                <span class="month-main">{{ row.biz_month }}</span>
                                <span class="month-sub">{{ row.biz_date }}</span>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="成交变动" width="130" align="right">
                        <template #default="{ row }">
                            <div class="money-cell">
                                <span
                                    class="money-main"
                                    :class="row.deal_delta < 0 ? 'neg-text' : row.deal_delta > 0 && row.record_type !== 'claim' ? 'pos-text' : ''"
                                >
                                    {{ formatDeltaMoney(row.deal_delta, row.record_type !== 'claim') }}
                                </span>
                                <span v-if="row.record_type === 'transfer'" class="money-sub">
                                    新价 ¥{{ formatMoney(row.deal_price) }}
                                </span>
                                <span v-else-if="row.record_type === 'withdraw'" class="money-sub">
                                    退客户 ¥{{ formatMoney(row.refund_amount) }}
                                </span>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="成本变动" width="124" align="right">
                        <template #default="{ row }">
                            <div class="money-cell">
                                <span class="money-main muted">
                                    {{ formatDeltaMoney(row.cost_delta, row.record_type !== 'claim') }}
                                </span>
                                <span v-if="row.record_type === 'transfer'" class="money-sub">
                                    新成本 ¥{{ formatMoney(row.cost) }}<template v-if="row.extra_loss > 0"> + 损{{ formatMoney(row.extra_loss) }}</template>
                                </span>
                                <span v-else-if="row.record_type === 'withdraw'" class="money-sub">
                                    不可退 ¥{{ formatMoney(row.cost) }}
                                </span>
                            </div>
                        </template>
                    </el-table-column>

                    <el-table-column label="计入本月利润" width="136" align="right">
                        <template #default="{ row }">
                            <span
                                class="profit-val"
                                :class="row.profit < 0 ? 'neg' : row.profit > 0 ? 'pos' : 'zero'"
                            >
                                {{ formatSignedMoney(row.profit, true) }}
                            </span>
                        </template>
                    </el-table-column>

                    <el-table-column prop="submitter_name" label="登记人" width="92" align="center">
                        <template #default="{ row }">
                            <span class="submitter-pill">{{ row.submitter_name || '-' }}</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="核对状态" width="94" align="center">
                        <template #default="{ row }">
                            <span v-if="row.confirm_status === CLAIM_CONFIRM_LOCKED" class="status-tag confirmed">
                                已确认
                            </span>
                            <span v-else class="status-tag pending">待核对</span>
                        </template>
                    </el-table-column>

                    <el-table-column label="操作" width="218" align="center" fixed="right">
                        <template #default="{ row }">
                            <div class="operation-wrapper">
                                <el-tooltip content="查看详情与订单链路" placement="top" :show-after="300">
                                    <button type="button" class="action-icon-btn view" @click="openDetailDialog(row)">
                                        <el-icon><View /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canCreate"
                                    :content="canChangeFromRow(row) ? '基于此单发起转刊' : getChangeDisabledTip(row)"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn transfer"
                                        :disabled="!canChangeFromRow(row)"
                                        @click="openLinkedChangeDialog(row, 'transfer')"
                                    >
                                        <el-icon><Switch /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canCreate"
                                    :content="canChangeFromRow(row) ? '基于此单发起撤稿' : getChangeDisabledTip(row)"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn withdraw"
                                        :disabled="!canChangeFromRow(row)"
                                        @click="openLinkedChangeDialog(row, 'withdraw')"
                                    >
                                        <el-icon><CircleClose /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canUpdate"
                                    :content="canEditRow(row) ? '编辑记录' : getEditDisabledTip(row)"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn edit"
                                        :disabled="!canEditRow(row)"
                                        @click="openEditDialog(row)"
                                    >
                                        <el-icon><Edit /></el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canConfirm"
                                    :content="row.confirm_status === CLAIM_CONFIRM_LOCKED ? '取消财务锁定' : '财务确认锁定'"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn"
                                        :class="row.confirm_status === CLAIM_CONFIRM_LOCKED ? 'unlock' : 'confirm'"
                                        @click="handleToggleConfirm(row)"
                                    >
                                        <el-icon>
                                            <Unlock v-if="row.confirm_status === CLAIM_CONFIRM_LOCKED" />
                                            <Lock v-else />
                                        </el-icon>
                                    </button>
                                </el-tooltip>

                                <el-tooltip
                                    v-if="canDelete"
                                    :content="canDeleteRow(row) ? '删除记录' : getDeleteDisabledTip(row)"
                                    placement="top"
                                    :show-after="300"
                                >
                                    <button
                                        type="button"
                                        class="action-icon-btn delete"
                                        :disabled="!canDeleteRow(row)"
                                        @click="handleDelete(row)"
                                    >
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

        <!-- 1. 新增 / 转刊 / 撤稿 / 编辑弹窗 -->
        <el-dialog
            v-model="formDialogVisible"
            :title="dialogTitle"
            width="640px"
            align-center
            destroy-on-close
        >
            <div class="dialog-scroll-body">
                <!-- 变更提示条（转刊/撤稿时醒目展示关联原单累计信息） -->
                <div v-if="formState.record_type !== 'claim'" class="change-banner" :class="formState.record_type">
                    <div class="cb-title">
                        <span class="type-pill" :class="formState.record_type">{{ typeLabel(formState.record_type) }}</span>
                        <span v-if="formState.parent_id > 0">
                            原单（{{ linkedOrigin.biz_month }}）不动，本次仅将差额计入 <strong>{{ formBizMonth }}</strong>
                        </span>
                        <span v-else>
                            未关联系统原单（补录历史老数据），差额计入 <strong>{{ formBizMonth }}</strong>
                        </span>
                    </div>
                    <div v-if="formState.parent_id > 0" class="cb-origin-meta">
                        <span>原累计成交：<strong>¥{{ formatMoney(linkedOrigin.deal_total) }}</strong></span>
                        <span>原累计成本：<strong>¥{{ formatMoney(linkedOrigin.cost_total) }}</strong></span>
                        <span>历史已记利润：<strong>{{ formatSignedMoney(linkedOrigin.profit_total, true) }}</strong></span>
                    </div>
                </div>

                <el-form
                    ref="claimFormRef"
                    :model="formState"
                    :rules="formRules"
                    label-width="106px"
                    class="claim-form"
                >
                    <!-- 顶部补录模式可切换类型与选择关联原单 -->
                    <el-form-item v-if="!editingId && standaloneChangeMode" label="业务类型" prop="record_type">
                        <el-radio-group v-model="formState.record_type" @change="handleChangeModeTypeSwitch">
                            <el-radio-button value="transfer">转刊</el-radio-button>
                            <el-radio-button value="withdraw">撤稿</el-radio-button>
                        </el-radio-group>
                    </el-form-item>

                    <el-form-item v-if="!editingId && standaloneChangeMode" label="关联原领款单">
                        <el-select
                            v-model="formState.parent_id"
                            filterable
                            remote
                            clearable
                            reserve-keyword
                            placeholder="搜索并关联系统内原单（留空则按历史老单手工补录）"
                            :remote-method="searchLinkOptions"
                            :loading="linkOptionsLoading"
                            style="width: 100%"
                            @change="handleSelectLinkOption"
                        >
                            <el-option
                                v-for="opt in linkOptions"
                                :key="opt.id"
                                :label="`[${opt.biz_month}] ${opt.article_info}（已记利 ¥${formatMoney(opt.chain_profit_total)}）`"
                                :value="opt.id"
                            />
                        </el-select>
                    </el-form-item>

                    <el-form-item label="文章信息" prop="article_info">
                        <el-input
                            v-model="formState.article_info"
                            :placeholder="
                                formState.record_type === 'transfer'
                                    ? '可更新为转刊后的新期刊与文章信息'
                                    : '如：赵鑫-龙源《艺术交流》1p岷县二郎山花儿的现状调查...'
                            "
                            maxlength="500"
                        />
                    </el-form-item>

                    <el-row :gutter="16">
                        <el-col :span="12">
                            <el-form-item label="业务日期" prop="biz_date">
                                <el-date-picker
                                    v-model="formState.biz_date"
                                    type="date"
                                    value-format="YYYY-MM-DD"
                                    placeholder="选择发生日期"
                                    style="width: 100%"
                                />
                            </el-form-item>
                        </el-col>
                        <el-col :span="12">
                            <el-form-item label="归属核算月">
                                <el-input :model-value="formBizMonth" disabled />
                            </el-form-item>
                        </el-col>
                    </el-row>

                    <!-- 无关联原单的补录模式：录入原单成交与原单成本 -->
                    <template v-if="formState.record_type !== 'claim' && !formState.parent_id">
                        <el-row :gutter="16">
                            <el-col :span="12">
                                <el-form-item label="原单成交价" prop="orig_deal_price">
                                    <el-input-number
                                        v-model="formState.orig_deal_price"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="100"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                            <el-col :span="12">
                                <el-form-item label="原单成本" prop="orig_cost">
                                    <el-input-number
                                        v-model="formState.orig_cost"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="50"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                        </el-row>
                        <el-form-item label="原领款月份">
                            <el-date-picker
                                v-model="formState.orig_biz_month"
                                type="month"
                                value-format="YYYY-MM"
                                placeholder="选填：如 2026-11"
                                clearable
                                style="width: 220px"
                            />
                        </el-form-item>
                    </template>

                    <!-- ① 领款金额字段 -->
                    <el-row v-if="formState.record_type === 'claim'" :gutter="16">
                        <el-col :span="12">
                            <el-form-item label="成交价 (元)" prop="deal_price">
                                <el-input-number
                                    v-model="formState.deal_price"
                                    :min="0"
                                    :max="99999999"
                                    :precision="2"
                                    :step="100"
                                    controls-position="right"
                                    style="width: 100%"
                                />
                            </el-form-item>
                        </el-col>
                        <el-col :span="12">
                            <el-form-item label="成本 (元)" prop="cost">
                                <el-input-number
                                    v-model="formState.cost"
                                    :min="0"
                                    :max="99999999"
                                    :precision="2"
                                    :step="50"
                                    controls-position="right"
                                    style="width: 100%"
                                />
                            </el-form-item>
                        </el-col>
                    </el-row>

                    <!-- ② 转刊金额字段 -->
                    <template v-else-if="formState.record_type === 'transfer'">
                        <el-row :gutter="16">
                            <el-col :span="12">
                                <el-form-item label="新成交价 (元)" prop="deal_price">
                                    <el-input-number
                                        v-model="formState.deal_price"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="100"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                            <el-col :span="12">
                                <el-form-item label="新刊成本 (元)" prop="cost">
                                    <el-input-number
                                        v-model="formState.cost"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="50"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                        </el-row>
                        <el-form-item label="原刊不可退损耗">
                            <el-input-number
                                v-model="formState.extra_loss"
                                :min="0"
                                :max="99999999"
                                :precision="2"
                                :step="50"
                                controls-position="right"
                                style="width: 220px"
                            />
                            <span class="field-hint">选填：若原期刊已扣审核/排版费无法退回，填此处</span>
                        </el-form-item>
                    </template>

                    <!-- ③ 撤稿金额字段（口径 A：严格财务净损益） -->
                    <template v-else-if="formState.record_type === 'withdraw'">
                        <el-row :gutter="16">
                            <el-col :span="12">
                                <el-form-item label="退还客户金额" prop="refund_amount">
                                    <el-input-number
                                        v-model="formState.refund_amount"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="100"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                            <el-col :span="12">
                                <el-form-item label="最终不可退成本" prop="cost">
                                    <el-input-number
                                        v-model="formState.cost"
                                        :min="0"
                                        :max="99999999"
                                        :precision="2"
                                        :step="50"
                                        controls-position="right"
                                        style="width: 100%"
                                    />
                                </el-form-item>
                            </el-col>
                        </el-row>
                        <div class="withdraw-tip-line">
                            提示：若全额退还客户且杂志社原成本全额退回（无损耗），不可退成本填 <strong>0</strong>，系统自动冲减 <strong>-{{ formatMoney(effectiveOrig.profit) }}</strong>；若有不可退成本或撤稿费，填写实际损耗总额即可。
                        </div>
                    </template>

                    <!-- 实时核算公式预览卡片 -->
                    <div class="formula-preview-card" :class="computedPreview.profit < 0 ? 'is-neg' : 'is-pos'">
                        <div class="fp-header">
                            <span class="fp-title">本月（{{ formBizMonth }}）自动核算预览</span>
                            <el-checkbox v-model="formState.is_manual_profit" size="small">
                                人工微调利润
                            </el-checkbox>
                        </div>

                        <div class="fp-grid">
                            <div class="fp-item">
                                <span class="k">计入本月成交变动</span>
                                <span class="v">{{ formatSignedMoney(computedPreview.dealDelta, formState.record_type !== 'claim') }}</span>
                            </div>
                            <div class="fp-item">
                                <span class="k">计入本月成本变动</span>
                                <span class="v">{{ formatSignedMoney(computedPreview.costDelta, formState.record_type !== 'claim') }}</span>
                            </div>
                            <div class="fp-item highlight">
                                <span class="k">计入本月利润</span>
                                <span class="v" :class="finalDisplayProfit < 0 ? 'neg' : 'pos'">
                                    {{ formatSignedMoney(finalDisplayProfit, true) }}
                                </span>
                            </div>
                        </div>

                        <div class="fp-formula">{{ computedPreview.formulaText }}</div>

                        <div v-if="formState.is_manual_profit" class="manual-profit-row">
                            <span class="mp-label">人工指定本月利润：</span>
                            <el-input-number
                                v-model="formState.manual_profit"
                                :min="-99999999"
                                :max="99999999"
                                :precision="2"
                                :step="50"
                                controls-position="right"
                                size="small"
                                style="width: 180px"
                            />
                        </div>
                    </div>

                    <el-form-item label="备注说明" prop="remark" style="margin-top: 14px">
                        <el-input
                            v-model="formState.remark"
                            type="textarea"
                            :rows="2"
                            placeholder="选填：收款方式、转刊原因、撤稿扣除费用说明等"
                        />
                    </el-form-item>
                </el-form>
            </div>

            <template #footer>
                <el-button @click="formDialogVisible = false">取消</el-button>
                <el-button type="primary" :loading="submitting" @click="handleSubmitForm">
                    {{ editingId ? '保存修改' : '确认提交' }}
                </el-button>
            </template>
        </el-dialog>

        <!-- 2. 详情与订单全链路时间轴弹窗 -->
        <el-dialog v-model="detailDialogVisible" title="领款流水详情与订单链路" width="720px" align-center destroy-on-close>
            <div v-if="detailData" class="dialog-scroll-body">
                <el-descriptions :column="2" border class="claim-detail-desc">
                    <el-descriptions-item label="文章信息" :span="2">
                        <div class="desc-copy-row">
                            <span>{{ detailData.item.article_info }}</span>
                            <el-button
                                link
                                type="primary"
                                size="small"
                                @click="handleCopyText('文章信息', detailData.item.article_info)"
                            >
                                复制
                            </el-button>
                        </div>
                    </el-descriptions-item>

                    <el-descriptions-item label="业务类型">
                        <span class="type-pill" :class="detailData.item.record_type">
                            {{ typeLabel(detailData.item.record_type) }}
                        </span>
                    </el-descriptions-item>
                    <el-descriptions-item label="归属月份 / 日期">
                        {{ detailData.item.biz_month }}（{{ detailData.item.biz_date }}）
                    </el-descriptions-item>

                    <el-descriptions-item label="计入本月成交">
                        {{ formatSignedMoney(detailData.item.deal_delta, detailData.item.record_type !== 'claim') }}
                    </el-descriptions-item>
                    <el-descriptions-item label="计入本月成本">
                        {{ formatSignedMoney(detailData.item.cost_delta, detailData.item.record_type !== 'claim') }}
                    </el-descriptions-item>

                    <el-descriptions-item label="计入本月利润">
                        <span
                            class="profit-val"
                            :class="detailData.item.profit < 0 ? 'neg' : detailData.item.profit > 0 ? 'pos' : 'zero'"
                        >
                            {{ formatSignedMoney(detailData.item.profit, true) }}
                        </span>
                        <span v-if="detailData.item.is_manual_profit === 1" class="mini-badge purple" style="margin-left: 8px">
                            人工微调
                        </span>
                    </el-descriptions-item>
                    <el-descriptions-item label="财务核对状态">
                        <span v-if="detailData.item.confirm_status === CLAIM_CONFIRM_LOCKED" class="status-tag confirmed">
                            已确认（{{ detailData.item.confirmer_name }} · {{ formatTime(detailData.item.confirmed_at) }}）
                        </span>
                        <span v-else class="status-tag pending">待核对</span>
                    </el-descriptions-item>

                    <el-descriptions-item label="业务原价 / 成本">
                        成交 ¥{{ formatMoney(detailData.item.deal_price) }} · 成本 ¥{{ formatMoney(detailData.item.cost) }}
                        <template v-if="detailData.item.refund_amount > 0">
                            · 退客户 ¥{{ formatMoney(detailData.item.refund_amount) }}
                        </template>
                        <template v-if="detailData.item.extra_loss > 0">
                            · 原刊损耗 ¥{{ formatMoney(detailData.item.extra_loss) }}
                        </template>
                    </el-descriptions-item>
                    <el-descriptions-item label="登记人">
                        {{ detailData.item.submitter_name || '-' }}
                    </el-descriptions-item>

                    <el-descriptions-item label="备注说明" :span="2">
                        <div class="remark-text">{{ detailData.item.remark || '无' }}</div>
                    </el-descriptions-item>
                </el-descriptions>

                <!-- 订单全链路时间轴 -->
                <div class="chain-section">
                    <div class="chain-header">
                        <span class="ch-title">订单全生命周期流水链路（共 {{ detailData.chain.length }} 笔）</span>
                        <span class="ch-total">
                            整单累计净成交 ¥{{ formatMoney(detailData.chain_deal_total) }} ·
                            累计净成本 ¥{{ formatMoney(detailData.chain_cost_total) }} ·
                            累计总利润
                            <strong :class="detailData.chain_profit_total < 0 ? 'neg-text' : 'pos-text'">
                                {{ formatSignedMoney(detailData.chain_profit_total, true) }}
                            </strong>
                        </span>
                    </div>

                    <div class="chain-timeline">
                        <div
                            v-for="(node, idx) in detailData.chain"
                            :key="node.id"
                            class="chain-node"
                            :class="{ current: node.id === detailData.item.id }"
                        >
                            <div class="node-dot" :class="node.record_type"></div>
                            <div class="node-body">
                                <div class="node-top">
                                    <span class="type-pill" :class="node.record_type">{{ typeLabel(node.record_type) }}</span>
                                    <span class="node-date">{{ node.biz_date }}（归属 {{ node.biz_month }}）</span>
                                    <span v-if="node.id === detailData.item.id" class="mini-badge sky">当前查看</span>
                                    <span class="node-step">#{{ idx + 1 }}</span>
                                </div>
                                <div class="node-title">{{ node.article_info }}</div>
                                <div class="node-nums">
                                    <span>本月成交变动：{{ formatSignedMoney(node.deal_delta, node.record_type !== 'claim') }}</span>
                                    <span>本月成本变动：{{ formatSignedMoney(node.cost_delta, node.record_type !== 'claim') }}</span>
                                    <span>
                                        计入当月利润：
                                        <strong :class="node.profit < 0 ? 'neg-text' : 'pos-text'">
                                            {{ formatSignedMoney(node.profit, true) }}
                                        </strong>
                                    </span>
                                </div>
                                <div v-if="node.remark" class="node-remark">备注：{{ node.remark }}</div>
                            </div>
                        </div>
                    </div>
                </div>
            </div>

            <template #footer>
                <el-button @click="detailDialogVisible = false">关闭</el-button>
            </template>
        </el-dialog>

        <!-- 3. 按业务员月度汇总弹窗 -->
        <el-dialog
            v-model="statsDialogVisible"
            :title="`业务员月度领款与利润汇总（${searchForm.biz_month || '全部月份'}）`"
            width="780px"
            align-center
            destroy-on-close
        >
            <div v-loading="statsLoading" class="dialog-scroll-body">
                <el-table :data="submitterStats" stripe border show-summary :summary-method="getStatsSummary">
                    <el-table-column prop="submitter_name" label="业务员" min-width="100" />
                    <el-table-column prop="claim_count" label="领款" width="70" align="center" />
                    <el-table-column prop="transfer_count" label="转刊" width="70" align="center" />
                    <el-table-column prop="withdraw_count" label="撤稿" width="70" align="center" />
                    <el-table-column label="净成交总额" width="125" align="right">
                        <template #default="{ row }">¥{{ formatMoney(row.net_deal_amount) }}</template>
                    </el-table-column>
                    <el-table-column label="净成本总额" width="120" align="right">
                        <template #default="{ row }">¥{{ formatMoney(row.net_cost_amount) }}</template>
                    </el-table-column>
                    <el-table-column label="净利润汇总" width="130" align="right">
                        <template #default="{ row }">
                            <span
                                class="profit-val"
                                :class="row.net_profit_amount < 0 ? 'neg' : row.net_profit_amount > 0 ? 'pos' : 'zero'"
                            >
                                {{ formatSignedMoney(row.net_profit_amount, true) }}
                            </span>
                        </template>
                    </el-table-column>
                    <el-table-column label="已核对" width="84" align="center">
                        <template #default="{ row }">{{ row.confirmed_count }} / {{ row.total_count }}</template>
                    </el-table-column>
                </el-table>
            </div>
            <template #footer>
                <el-button @click="statsDialogVisible = false">关闭</el-button>
            </template>
        </el-dialog>
    </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from 'element-plus'
import {
    Document,
    Money,
    Coin,
    TrendCharts,
    Search,
    DataAnalysis,
    Download,
    Switch,
    Plus,
    View,
    CircleClose,
    Edit,
    Lock,
    Unlock,
    Delete,
} from '@element-plus/icons-vue'
import dayjs from 'dayjs'
import useUserStore from '@/store/modules/user'
import { copyTextToClipboard } from '@/utils/clipboard'
import {
    CLAIM_CONFIRM_PENDING,
    CLAIM_CONFIRM_LOCKED,
    reqClaimList,
    reqClaimDetail,
    reqClaimLinkOptions,
    reqClaimSubmitterStats,
    reqCreateClaim,
    reqUpdateClaim,
    reqConfirmClaim,
    reqBatchConfirmClaims,
    reqDeleteClaim,
    reqExportClaimsCSV,
    type ClaimRecord,
    type ClaimSummary,
    type ClaimDetailData,
    type ClaimLinkOption,
    type SubmitterStatItem,
} from '@/api/claim'

defineOptions({
    name: 'ClaimManage',
})

const userStore = useUserStore()
const currentMonth = dayjs().format('YYYY-MM')

// 权限计算
const canViewAll = computed(() => userStore.hasPermission('claim:view_all') || userStore.hasPermission('claim:confirm'))
const canCreate = computed(() => userStore.hasPermission('claim:create'))
const canUpdate = computed(() => userStore.hasPermission('claim:update'))
const canDelete = computed(() => userStore.hasPermission('claim:delete'))
const canConfirm = computed(() => userStore.hasPermission('claim:confirm'))
const canExport = computed(() => userStore.hasPermission('claim:export'))

// 列表与汇总状态
const loading = ref(false)
const claimList = ref<ClaimRecord[]>([])
const total = ref(0)
const selectedIds = ref<number[]>([])
const batchLoading = ref(false)
const exporting = ref(false)

const summary = reactive<ClaimSummary>({
    biz_month: currentMonth,
    total_count: 0,
    claim_count: 0,
    transfer_count: 0,
    withdraw_count: 0,
    net_deal_amount: 0,
    net_cost_amount: 0,
    net_profit_amount: 0,
    pending_confirm_count: 0,
    confirmed_count: 0,
})

const searchForm = reactive({
    page_number: 1,
    page_size: 15,
    biz_month: currentMonth as string | null,
    keyword: '',
    record_type: '',
    submitter_name: '',
    confirm_status: null as number | null,
})

const summaryMonthLabel = computed(() => {
    const m = searchForm.biz_month
    if (!m) return '累计'
    if (m === currentMonth) return `本月（${Number(m.slice(5, 7))}月）`
    return `${m} `
})

const trimSearchFields = () => {
    searchForm.keyword = searchForm.keyword.trim()
    searchForm.submitter_name = searchForm.submitter_name.trim()
}

const fetchList = async () => {
    loading.value = true
    try {
        trimSearchFields()
        const res = await reqClaimList({
            page_number: searchForm.page_number,
            page_size: searchForm.page_size,
            biz_month: searchForm.biz_month || '',
            keyword: searchForm.keyword,
            record_type: searchForm.record_type,
            submitter_name: searchForm.submitter_name,
            confirm_status: searchForm.confirm_status,
        })
        if (res.code === 200 && res.data) {
            claimList.value = res.data.items || []
            total.value = res.data.total || 0
            if (res.data.summary) {
                Object.assign(summary, res.data.summary)
            }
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
    searchForm.page_number = 1
    searchForm.biz_month = currentMonth
    searchForm.keyword = ''
    searchForm.record_type = ''
    searchForm.submitter_name = ''
    searchForm.confirm_status = null
    fetchList()
}

const handleSelectionChange = (rows: ClaimRecord[]) => {
    selectedIds.value = rows.map((r) => r.id)
}

// 行级按钮权限判断
const canChangeFromRow = (row: ClaimRecord) => {
    if (row.record_type === 'withdraw') return false
    if (row.latest_status !== 'normal') return false
    if (row.has_children) return false
    return true
}

const getChangeDisabledTip = (row: ClaimRecord) => {
    if (row.record_type === 'withdraw' || row.latest_status === 'withdrawn') {
        return '该文章已撤稿，不可再发起转刊或撤稿'
    }
    return '该记录已有后续转刊/撤稿流水，请在最新一条记录上操作'
}

const canEditRow = (row: ClaimRecord) => {
    if (row.confirm_status === CLAIM_CONFIRM_LOCKED) return false
    if (row.has_children) return false
    if (!canConfirm.value && row.biz_month !== currentMonth) return false
    return true
}

const getEditDisabledTip = (row: ClaimRecord) => {
    if (row.confirm_status === CLAIM_CONFIRM_LOCKED) return '已由财务确认锁定，需先取消锁定'
    if (row.has_children) return '已有下游转刊/撤稿流水，原单不可修改金额'
    if (!canConfirm.value && row.biz_month !== currentMonth) return '历史月份单据已封账，如需变更请发起转刊或撤稿'
    return '编辑记录'
}

const canDeleteRow = (row: ClaimRecord) => {
    if (row.confirm_status === CLAIM_CONFIRM_LOCKED) return false
    if (row.has_children) return false
    if (!canConfirm.value && row.biz_month !== currentMonth) return false
    return true
}

const getDeleteDisabledTip = (row: ClaimRecord) => {
    if (row.confirm_status === CLAIM_CONFIRM_LOCKED) return '已由财务确认锁定，需先取消锁定'
    if (row.has_children) return '存在下游关联转刊/撤稿单，请先删除下游记录'
    if (!canConfirm.value && row.biz_month !== currentMonth) return '历史月份单据已封账，普通用户不可删除'
    return '删除记录'
}

// ==========================================
// 1. 新增 / 转刊 / 撤稿 / 编辑弹窗逻辑
// ==========================================
const formDialogVisible = ref(false)
const submitting = ref(false)
const editingId = ref<number | null>(null)
const standaloneChangeMode = ref(false)
const claimFormRef = ref<FormInstance>()

const linkOptionsLoading = ref(false)
const linkOptions = ref<ClaimLinkOption[]>([])

const linkedOrigin = reactive({
    deal_total: 0,
    cost_total: 0,
    profit_total: 0,
    biz_month: '',
})

const formState = reactive({
    record_type: 'claim' as 'claim' | 'transfer' | 'withdraw',
    parent_id: 0 as number | undefined,
    article_info: '',
    biz_date: dayjs().format('YYYY-MM-DD'),
    deal_price: 0,
    cost: 0,
    refund_amount: 0,
    extra_loss: 0,
    orig_deal_price: 0,
    orig_cost: 0,
    orig_biz_month: '',
    is_manual_profit: false,
    manual_profit: 0,
    remark: '',
})

const formRules: FormRules = {
    article_info: [{ required: true, message: '请输入文章信息', trigger: 'blur' }],
    biz_date: [{ required: true, message: '请选择业务日期', trigger: 'change' }],
}

const formBizMonth = computed(() => {
    return formState.biz_date ? formState.biz_date.slice(0, 7) : currentMonth
})

const dialogTitle = computed(() => {
    if (editingId.value) {
        return `编辑${typeLabel(formState.record_type)}记录`
    }
    if (formState.record_type === 'claim') return '新增领款记录'
    if (formState.record_type === 'transfer') return '发起转刊（差额计入当月）'
    return '发起撤稿（口径 A 严格冲减当月）'
})

// 当前参与公式计算的原单累计基准
const effectiveOrig = computed(() => {
    if (formState.parent_id && formState.parent_id > 0) {
        return {
            deal: linkedOrigin.deal_total,
            cost: linkedOrigin.cost_total,
            profit: linkedOrigin.profit_total,
        }
    }
    const od = Number(formState.orig_deal_price) || 0
    const oc = Number(formState.orig_cost) || 0
    return {
        deal: od,
        cost: oc,
        profit: round2(od - oc),
    }
})

// 实时预览公式计算（与后端 computeLedgerFields 100% 同源）
const computedPreview = computed(() => {
    const dp = Number(formState.deal_price) || 0
    const cs = Number(formState.cost) || 0
    const rf = Number(formState.refund_amount) || 0
    const el = Number(formState.extra_loss) || 0
    const orig = effectiveOrig.value

    if (formState.record_type === 'claim') {
        const profit = round2(dp - cs)
        return {
            dealDelta: round2(dp),
            costDelta: round2(cs),
            profit,
            formulaText: `公式：成交价 ¥${formatMoney(dp)} − 成本 ¥${formatMoney(cs)} = 利润 ${formatSignedMoney(profit, true)}`,
        }
    }

    if (formState.record_type === 'transfer') {
        const dealDelta = round2(dp - orig.deal)
        const costDelta = round2(cs + el - orig.cost)
        const newTotalProfit = round2(dp - cs - el)
        const profit = round2(newTotalProfit - orig.profit)
        return {
            dealDelta,
            costDelta,
            profit,
            formulaText: `公式：新单总利润 (¥${formatMoney(dp)} − ¥${formatMoney(cs)}${el > 0 ? ` − 损¥${formatMoney(el)}` : ''} = ¥${formatMoney(newTotalProfit)}) − 原已记利润 ¥${formatMoney(orig.profit)} = 本月差额 ${formatSignedMoney(profit, true)}`,
        }
    }

    // withdraw (口径 A)
    const dealDelta = round2(-rf)
    const costDelta = round2(cs - orig.cost)
    const finalProfit = round2(orig.deal - rf - cs)
    const profit = round2(finalProfit - orig.profit)
    return {
        dealDelta,
        costDelta,
        profit,
        formulaText: `公式：终局利润 (原成交 ¥${formatMoney(orig.deal)} − 退客户 ¥${formatMoney(rf)} − 不可退成本 ¥${formatMoney(cs)} = ¥${formatMoney(finalProfit)}) − 原已记利润 ¥${formatMoney(orig.profit)} = 本月冲减 ${formatSignedMoney(profit, true)}`,
    }
})

const finalDisplayProfit = computed(() => {
    return formState.is_manual_profit ? Number(formState.manual_profit) || 0 : computedPreview.value.profit
})

const resetFormState = () => {
    editingId.value = null
    standaloneChangeMode.value = false
    linkedOrigin.deal_total = 0
    linkedOrigin.cost_total = 0
    linkedOrigin.profit_total = 0
    linkedOrigin.biz_month = ''
    formState.record_type = 'claim'
    formState.parent_id = 0
    formState.article_info = ''
    formState.biz_date = dayjs().format('YYYY-MM-DD')
    formState.deal_price = 0
    formState.cost = 0
    formState.refund_amount = 0
    formState.extra_loss = 0
    formState.orig_deal_price = 0
    formState.orig_cost = 0
    formState.orig_biz_month = ''
    formState.is_manual_profit = false
    formState.manual_profit = 0
    formState.remark = ''
}

const openCreateClaimDialog = () => {
    resetFormState()
    formState.record_type = 'claim'
    formDialogVisible.value = true
}

const searchLinkOptions = async (keyword = '') => {
    linkOptionsLoading.value = true
    try {
        const res = await reqClaimLinkOptions(keyword)
        if (res.code === 200) {
            linkOptions.value = res.data || []
        }
    } finally {
        linkOptionsLoading.value = false
    }
}

const openStandaloneChangeDialog = () => {
    resetFormState()
    standaloneChangeMode.value = true
    formState.record_type = 'withdraw'
    formState.parent_id = undefined
    searchLinkOptions('')
    formDialogVisible.value = true
}

const handleSelectLinkOption = (val: number | undefined) => {
    if (!val) {
        linkedOrigin.deal_total = 0
        linkedOrigin.cost_total = 0
        linkedOrigin.profit_total = 0
        linkedOrigin.biz_month = ''
        return
    }
    const found = linkOptions.value.find((o) => o.id === val)
    if (!found) return
    linkedOrigin.deal_total = found.chain_deal_total
    linkedOrigin.cost_total = found.chain_cost_total
    linkedOrigin.profit_total = found.chain_profit_total
    linkedOrigin.biz_month = found.biz_month
    formState.article_info = found.article_info
    if (formState.record_type === 'transfer') {
        formState.deal_price = found.chain_deal_total
        formState.cost = found.chain_cost_total
        formState.extra_loss = 0
    } else {
        formState.refund_amount = found.chain_deal_total
        formState.cost = 0
    }
}

const handleChangeModeTypeSwitch = () => {
    if (formState.parent_id && formState.parent_id > 0) {
        if (formState.record_type === 'transfer') {
            formState.deal_price = linkedOrigin.deal_total
            formState.cost = linkedOrigin.cost_total
            formState.extra_loss = 0
        } else {
            formState.refund_amount = linkedOrigin.deal_total
            formState.cost = 0
        }
    }
}

// 从列表行内直接发起转刊 / 撤稿（自动拉取整链累计财务快照）
const openLinkedChangeDialog = async (row: ClaimRecord, targetType: 'transfer' | 'withdraw') => {
    resetFormState()
    try {
        const res = await reqClaimDetail(row.id)
        if (res.code !== 200 || !res.data) {
            ElMessage.error(res.msg || '获取原单信息失败')
            return
        }
        const detail = res.data
        formState.record_type = targetType
        formState.parent_id = row.id
        formState.article_info = row.article_info
        linkedOrigin.deal_total = detail.chain_deal_total
        linkedOrigin.cost_total = detail.chain_cost_total
        linkedOrigin.profit_total = detail.chain_profit_total
        linkedOrigin.biz_month = row.biz_month

        if (targetType === 'transfer') {
            formState.deal_price = detail.chain_deal_total
            formState.cost = detail.chain_cost_total
            formState.extra_loss = 0
        } else {
            // 撤稿默认全额退还客户 + 不可退成本为 0 => 利润自动等于 -原累计已记利润
            formState.refund_amount = detail.chain_deal_total
            formState.cost = 0
        }
        formDialogVisible.value = true
    } catch {
        ElMessage.error('获取原单信息失败')
    }
}

const openEditDialog = (row: ClaimRecord) => {
    resetFormState()
    editingId.value = row.id
    formState.record_type = row.record_type
    formState.parent_id = row.parent_id
    formState.article_info = row.article_info
    formState.biz_date = row.biz_date
    formState.deal_price = row.deal_price
    formState.cost = row.cost
    formState.refund_amount = row.refund_amount
    formState.extra_loss = row.extra_loss
    formState.orig_deal_price = row.orig_deal_price
    formState.orig_cost = row.orig_cost
    formState.orig_biz_month = row.orig_biz_month
    formState.is_manual_profit = row.is_manual_profit === 1
    formState.manual_profit = row.profit
    formState.remark = row.remark

    if (row.parent_id > 0) {
        linkedOrigin.deal_total = row.orig_deal_price
        linkedOrigin.cost_total = row.orig_cost
        linkedOrigin.profit_total = row.orig_profit
        linkedOrigin.biz_month = row.orig_biz_month
    }
    formDialogVisible.value = true
}

const handleSubmitForm = async () => {
    if (!claimFormRef.value) return
    await claimFormRef.value.validate(async (valid) => {
        if (!valid) return
        submitting.value = true
        try {
            const payload = {
                record_type: formState.record_type,
                parent_id: formState.parent_id || 0,
                article_info: formState.article_info.trim(),
                biz_date: formState.biz_date,
                deal_price: Number(formState.deal_price) || 0,
                cost: Number(formState.cost) || 0,
                refund_amount: Number(formState.refund_amount) || 0,
                extra_loss: Number(formState.extra_loss) || 0,
                orig_deal_price: Number(formState.orig_deal_price) || 0,
                orig_cost: Number(formState.orig_cost) || 0,
                orig_biz_month: formState.orig_biz_month || '',
                is_manual_profit: formState.is_manual_profit,
                manual_profit: Number(formState.manual_profit) || 0,
                remark: formState.remark.trim(),
            }

            const res = editingId.value
                ? await reqUpdateClaim(editingId.value, payload)
                : await reqCreateClaim(payload)

            if (res.code === 200) {
                ElMessage.success(editingId.value ? '修改已保存' : `${typeLabel(formState.record_type)}记录登记成功`)
                formDialogVisible.value = false
                fetchList()
            } else {
                ElMessage.error(res.msg || '操作失败')
            }
        } finally {
            submitting.value = false
        }
    })
}

// ==========================================
// 2. 财务核对锁定 / 批量锁定 / 删除 / 导出
// ==========================================
const handleToggleConfirm = async (row: ClaimRecord) => {
    const nextStatus = row.confirm_status === CLAIM_CONFIRM_LOCKED ? CLAIM_CONFIRM_PENDING : CLAIM_CONFIRM_LOCKED
    const actionText = nextStatus === CLAIM_CONFIRM_LOCKED ? '确认锁定' : '取消锁定'
    try {
        await ElMessageBox.confirm(
            nextStatus === CLAIM_CONFIRM_LOCKED
                ? `确认核对无误并锁定「${row.article_info}」？锁定后普通业务员将不可修改或删除该记录。`
                : `确定要取消锁定「${row.article_info}」吗？`,
            actionText,
            { type: nextStatus === CLAIM_CONFIRM_LOCKED ? 'info' : 'warning' },
        )
        const res = await reqConfirmClaim(row.id, nextStatus)
        if (res.code === 200) {
            ElMessage.success(`已${actionText}`)
            fetchList()
        } else {
            ElMessage.error(res.msg || `${actionText}失败`)
        }
    } catch {
        // cancelled
    }
}

const handleBatchConfirm = async (targetStatus: number) => {
    if (selectedIds.value.length === 0) return
    const actionText = targetStatus === CLAIM_CONFIRM_LOCKED ? '批量确认锁定' : '批量取消锁定'
    try {
        await ElMessageBox.confirm(`确定对已勾选的 ${selectedIds.value.length} 条记录执行「${actionText}」吗？`, actionText, {
            type: 'warning',
        })
        batchLoading.value = true
        const res = await reqBatchConfirmClaims(selectedIds.value, targetStatus)
        if (res.code === 200) {
            ElMessage.success(`${actionText}成功（影响 ${res.data?.affected ?? selectedIds.value.length} 条）`)
            selectedIds.value = []
            fetchList()
        } else {
            ElMessage.error(res.msg || `${actionText}失败`)
        }
    } catch {
        // cancelled
    } finally {
        batchLoading.value = false
    }
}

const handleDelete = async (row: ClaimRecord) => {
    try {
        await ElMessageBox.confirm(
            `确定要删除「${typeLabel(row.record_type)} · ${row.article_info}」吗？删除后将无法恢复。`,
            '删除确认',
            { type: 'warning', confirmButtonText: '确认删除', cancelButtonText: '取消' },
        )
        const res = await reqDeleteClaim(row.id)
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

const handleExportCSV = async () => {
    exporting.value = true
    try {
        trimSearchFields()
        const blob = await reqExportClaimsCSV({
            biz_month: searchForm.biz_month || '',
            keyword: searchForm.keyword,
            record_type: searchForm.record_type,
            submitter_name: searchForm.submitter_name,
            confirm_status: searchForm.confirm_status,
        })
        const url = window.URL.createObjectURL(new Blob([blob], { type: 'text/csv;charset=utf-8;' }))
        const link = document.createElement('a')
        link.href = url
        link.download = `领款管理报表_${searchForm.biz_month || '全部月份'}_${dayjs().format('YYYYMMDD')}.csv`
        document.body.appendChild(link)
        link.click()
        document.body.removeChild(link)
        window.URL.revokeObjectURL(url)
        ElMessage.success('报表已开始下载')
    } catch {
        ElMessage.error('导出报表失败')
    } finally {
        exporting.value = false
    }
}

// ==========================================
// 3. 详情与链路时间轴 / 按业务员汇总弹窗
// ==========================================
const detailDialogVisible = ref(false)
const detailData = ref<ClaimDetailData | null>(null)

const openDetailDialog = async (row: ClaimRecord) => {
    try {
        const res = await reqClaimDetail(row.id)
        if (res.code === 200 && res.data) {
            detailData.value = res.data
            detailDialogVisible.value = true
        } else {
            ElMessage.error(res.msg || '获取详情失败')
        }
    } catch {
        ElMessage.error('获取详情失败')
    }
}

const statsDialogVisible = ref(false)
const statsLoading = ref(false)
const submitterStats = ref<SubmitterStatItem[]>([])

const openStatsDialog = async () => {
    statsDialogVisible.value = true
    statsLoading.value = true
    try {
        const res = await reqClaimSubmitterStats(searchForm.biz_month || '')
        if (res.code === 200) {
            submitterStats.value = res.data || []
        }
    } finally {
        statsLoading.value = false
    }
}

const getStatsSummary = ({ data }: { data: SubmitterStatItem[] }) => {
    const claimSum = data.reduce((a, b) => a + b.claim_count, 0)
    const transferSum = data.reduce((a, b) => a + b.transfer_count, 0)
    const withdrawSum = data.reduce((a, b) => a + b.withdraw_count, 0)
    const dealSum = data.reduce((a, b) => a + b.net_deal_amount, 0)
    const costSum = data.reduce((a, b) => a + b.net_cost_amount, 0)
    const profitSum = data.reduce((a, b) => a + b.net_profit_amount, 0)
    const confSum = data.reduce((a, b) => a + b.confirmed_count, 0)
    const totalSum = data.reduce((a, b) => a + b.total_count, 0)
    return [
        '总计',
        String(claimSum),
        String(transferSum),
        String(withdrawSum),
        `¥${formatMoney(dealSum)}`,
        `¥${formatMoney(costSum)}`,
        formatSignedMoney(profitSum, true),
        `${confSum} / ${totalSum}`,
    ]
}

// ==========================================
// 通用格式化工具
// ==========================================
const round2 = (v: number) => Math.round(v * 100) / 100

const typeLabel = (rt: string) => {
    if (rt === 'claim') return '领款'
    if (rt === 'transfer') return '转刊'
    if (rt === 'withdraw') return '撤稿'
    return rt
}

const formatMoney = (v: number | string | undefined) => {
    const n = Number(v) || 0
    return n.toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

const formatSignedMoney = (v: number | undefined, showPlus: boolean) => {
    const n = Number(v) || 0
    if (n < 0) return `-¥${formatMoney(Math.abs(n))}`
    if (n > 0 && showPlus) return `+¥${formatMoney(n)}`
    return `¥${formatMoney(n)}`
}

const formatDeltaMoney = (v: number | undefined, showPlus: boolean) => {
    return formatSignedMoney(v, showPlus)
}

const formatTime = (ts: number) => {
    if (!ts) return '-'
    return dayjs(ts * 1000).format('YYYY-MM-DD HH:mm')
}

const handleCopyText = async (label: string, value: string) => {
    const ok = await copyTextToClipboard(value)
    if (ok) {
        ElMessage.success(`${label}已复制`)
    } else {
        ElMessage.error('复制失败，请手动复制')
    }
}

onMounted(() => {
    fetchList()
})
</script>

<style scoped lang="scss">
.claim-page {
    display: flex;
    flex-direction: column;
    gap: 16px;
}

.summary-row {
    .stat-card {
        background: #ffffff;
        border: 1px solid #e2e8f0;
        border-radius: 12px;
        padding: 16px 18px;
        display: flex;
        align-items: center;
        gap: 14px;
        height: 100%;
        box-shadow: 0 1px 2px rgba(15, 23, 42, 0.03);

        &.profit-highlight {
            border-color: #bbf7d0;
            background: linear-gradient(135deg, #ffffff 0%, #f0fdf4 100%);

            &.is-loss {
                border-color: #fecdd3;
                background: linear-gradient(135deg, #ffffff 0%, #fff1f2 100%);
            }
        }

        .stat-icon {
            width: 42px;
            height: 42px;
            border-radius: 10px;
            display: flex;
            align-items: center;
            justify-content: center;
            flex-shrink: 0;

            &.blue {
                background: #eff6ff;
                color: #2563eb;
            }
            &.indigo {
                background: #eef2ff;
                color: #4f46e5;
            }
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
        }

        .stat-body {
            display: flex;
            flex-direction: column;
            gap: 2px;
            min-width: 0;

            .stat-label {
                font-size: 12.5px;
                color: #64748b;
                font-weight: 500;
            }

            .stat-val-row {
                display: flex;
                align-items: baseline;
                gap: 4px;

                .stat-val {
                    font-size: 20px;
                    font-weight: 700;
                    color: #0f172a;
                    font-variant-numeric: tabular-nums;

                    &.is-negative,
                    &.profit-neg {
                        color: #dc2626;
                    }

                    &.profit-pos {
                        color: #059669;
                    }
                }

                .stat-unit {
                    font-size: 12px;
                    color: #64748b;
                    font-weight: 600;
                }
            }

            .stat-sub {
                font-size: 11.5px;
                color: #94a3b8;
                white-space: nowrap;
                overflow: hidden;
                text-overflow: ellipsis;
            }
        }
    }
}

.main-card {
    border-radius: 12px;
    border: 1px solid #e2e8f0;

    :deep(.el-card__body) {
        padding: 18px 20px;
    }
}

.filter-bar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 10px;
    padding-bottom: 16px;
    border-bottom: 1px solid #f1f5f9;

    .filter-month {
        width: 146px;
    }

    .filter-keyword {
        width: 240px;
    }

    .filter-select {
        width: 120px;
    }

    .filter-submitter {
        width: 138px;
    }
}

.table-toolbar {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 14px 0 12px;

    .toolbar-left {
        display: flex;
        align-items: center;
        gap: 10px;

        .table-title {
            font-size: 15px;
            font-weight: 700;
            color: #0f172a;
            margin: 0;
        }

        .total-pill {
            font-size: 12px;
            color: #475569;
            background: #f1f5f9;
            padding: 3px 10px;
            border-radius: 999px;

            strong {
                color: #2563eb;
                font-weight: 700;
            }
        }
    }

    .toolbar-right {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 8px;
    }
}

.table-container {
    border: 1px solid #e2e8f0;
    border-radius: 10px;
    overflow: hidden;

    :deep(.el-table) {
        --el-table-header-bg-color: #f8fafc;
        --el-table-header-text-color: #475569;
        --el-table-row-hover-bg-color: #f8fafc;

        th.el-table__cell {
            font-weight: 600;
            font-size: 12.5px;
            padding: 11px 0;
        }

        td.el-table__cell {
            padding: 11px 0;
        }
    }
}

.type-pill {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 2px 9px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;

    &.claim {
        background: #eff6ff;
        color: #1d4ed8;
        border: 1px solid #bfdbfe;
    }

    &.transfer {
        background: #fffbeb;
        color: #b45309;
        border: 1px solid #fde68a;
    }

    &.withdraw {
        background: #fef2f2;
        color: #b91c1c;
        border: 1px solid #fecaca;
    }
}

.title-cell {
    display: flex;
    flex-direction: column;
    gap: 5px;
    min-width: 0;

    .title-link {
        font-size: 13.5px;
        font-weight: 600;
        color: #0f172a;
        cursor: pointer;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;

        &:hover {
            color: #2563eb;
            text-decoration: underline;
        }
    }

    .meta-badges {
        display: flex;
        flex-wrap: wrap;
        gap: 4px;
    }
}

.mini-badge {
    display: inline-flex;
    align-items: center;
    padding: 1px 6px;
    border-radius: 4px;
    font-size: 11px;
    font-weight: 500;
    line-height: 1.5;

    &.sky {
        background: #e0f2fe;
        color: #0369a1;
    }
    &.amber {
        background: #fef3c7;
        color: #92400e;
    }
    &.rose {
        background: #ffe4e6;
        color: #be123c;
    }
    &.slate {
        background: #f1f5f9;
        color: #475569;
    }
    &.purple {
        background: #f3e8ff;
        color: #7e22ce;
    }
}

.month-cell {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 2px;

    .month-main {
        font-size: 13px;
        font-weight: 600;
        color: #1e293b;
        font-variant-numeric: tabular-nums;
    }

    .month-sub {
        font-size: 11px;
        color: #94a3b8;
        font-variant-numeric: tabular-nums;
    }
}

.money-cell {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;

    .money-main {
        font-size: 13.5px;
        font-weight: 600;
        color: #0f172a;
        font-variant-numeric: tabular-nums;

        &.muted {
            color: #475569;
            font-weight: 500;
        }
    }

    .money-sub {
        font-size: 11px;
        color: #94a3b8;
        font-variant-numeric: tabular-nums;
    }
}

.profit-val {
    font-size: 14px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;

    &.pos {
        color: #059669;
    }
    &.neg {
        color: #dc2626;
    }
    &.zero {
        color: #64748b;
    }
}

.pos-text {
    color: #059669;
}
.neg-text {
    color: #dc2626;
}

.submitter-pill {
    display: inline-block;
    padding: 2px 8px;
    border-radius: 6px;
    background: #f1f5f9;
    color: #334155;
    font-size: 12px;
    font-weight: 500;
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

    &.confirmed {
        background: #ecfdf5;
        color: #047857;
        border: 1px solid #a7f3d0;
    }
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

    &:hover:not(:disabled) {
        transform: translateY(-1px);
    }

    &:disabled {
        opacity: 0.38;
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
    &.transfer {
        color: #d97706;
        background: #fffbeb;
        border-color: #fde68a;
        &:hover:not(:disabled) {
            color: #b45309;
            background: #fef3c7;
            border-color: #fcd34d;
        }
    }
    &.withdraw {
        color: #e11d48;
        background: #fff1f2;
        border-color: #fecdd3;
        &:hover:not(:disabled) {
            color: #be123c;
            background: #ffe4e6;
            border-color: #fda4af;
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
    &.confirm {
        color: #059669;
        background: #ecfdf5;
        border-color: #a7f3d0;
        &:hover:not(:disabled) {
            color: #047857;
            background: #d1fae5;
            border-color: #6ee7b7;
        }
    }
    &.unlock {
        color: #6366f1;
        background: #eef2ff;
        border-color: #c7d2fe;
        &:hover:not(:disabled) {
            color: #4f46e5;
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

.pagination-container {
    margin-top: 16px;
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

.change-banner {
    border-radius: 10px;
    padding: 12px 14px;
    margin-bottom: 14px;
    border: 1px solid #e2e8f0;
    background: #f8fafc;

    &.transfer {
        background: #fffbeb;
        border-color: #fde68a;
    }

    &.withdraw {
        background: #fff1f2;
        border-color: #fecdd3;
    }

    .cb-title {
        display: flex;
        align-items: center;
        gap: 8px;
        font-size: 13px;
        color: #334155;
    }

    .cb-origin-meta {
        margin-top: 8px;
        padding-top: 8px;
        border-top: 1px dashed rgba(100, 116, 139, 0.25);
        display: flex;
        flex-wrap: wrap;
        gap: 16px;
        font-size: 12.5px;
        color: #475569;
    }
}

.claim-form {
    :deep(.el-form-item) {
        margin-bottom: 14px;
    }

    :deep(> .el-form-item:last-child) {
        margin-bottom: 4px;
    }

    .field-hint {
        margin-left: 10px;
        font-size: 12px;
        color: #94a3b8;
    }
}

.withdraw-tip-line {
    margin: -4px 0 12px 106px;
    font-size: 12px;
    line-height: 1.5;
    color: #64748b;
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: 6px;
    padding: 7px 10px;
}

.formula-preview-card {
    margin-left: 106px;
    border-radius: 10px;
    padding: 12px 14px;
    border: 1px solid #bbf7d0;
    background: #f0fdf4;

    &.is-neg {
        border-color: #fecdd3;
        background: #fff1f2;
    }

    .fp-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        margin-bottom: 8px;

        .fp-title {
            font-size: 12.5px;
            font-weight: 700;
            color: #1e293b;
        }
    }

    .fp-grid {
        display: grid;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        gap: 8px;

        .fp-item {
            background: rgba(255, 255, 255, 0.8);
            border-radius: 8px;
            padding: 8px 10px;
            display: flex;
            flex-direction: column;
            gap: 2px;

            .k {
                font-size: 11px;
                color: #64748b;
            }

            .v {
                font-size: 14px;
                font-weight: 700;
                color: #0f172a;
                font-variant-numeric: tabular-nums;

                &.pos {
                    color: #059669;
                }
                &.neg {
                    color: #dc2626;
                }
            }
        }
    }

    .fp-formula {
        margin-top: 8px;
        font-size: 11.5px;
        color: #475569;
        line-height: 1.5;
    }

    .manual-profit-row {
        margin-top: 10px;
        padding-top: 10px;
        border-top: 1px dashed rgba(100, 116, 139, 0.3);
        display: flex;
        align-items: center;
        gap: 8px;

        .mp-label {
            font-size: 12.5px;
            font-weight: 600;
            color: #334155;
        }
    }
}

.claim-detail-desc {
    :deep(.el-descriptions__label) {
        width: 118px;
        min-width: 118px;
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

.remark-text {
    white-space: pre-wrap;
    line-height: 1.6;
    color: #334155;
}

.chain-section {
    margin-top: 18px;
    padding-top: 14px;
    border-top: 1px solid #e2e8f0;

    .chain-header {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 8px;
        margin-bottom: 12px;

        .ch-title {
            font-size: 13.5px;
            font-weight: 700;
            color: #0f172a;
        }

        .ch-total {
            font-size: 12px;
            color: #475569;
        }
    }

    .chain-timeline {
        display: flex;
        flex-direction: column;
        gap: 10px;
    }

    .chain-node {
        display: flex;
        gap: 10px;
        padding: 10px 12px;
        border-radius: 8px;
        border: 1px solid #e2e8f0;
        background: #ffffff;

        &.current {
            border-color: #93c5fd;
            background: #f8fafc;
        }

        .node-dot {
            width: 10px;
            height: 10px;
            border-radius: 50%;
            margin-top: 6px;
            flex-shrink: 0;

            &.claim {
                background: #2563eb;
            }
            &.transfer {
                background: #d97706;
            }
            &.withdraw {
                background: #dc2626;
            }
        }

        .node-body {
            flex: 1;
            min-width: 0;

            .node-top {
                display: flex;
                align-items: center;
                gap: 8px;
                margin-bottom: 4px;

                .node-date {
                    font-size: 12px;
                    color: #64748b;
                }

                .node-step {
                    margin-left: auto;
                    font-size: 11px;
                    color: #94a3b8;
                    font-weight: 600;
                }
            }

            .node-title {
                font-size: 13px;
                font-weight: 600;
                color: #1e293b;
                margin-bottom: 4px;
            }

            .node-nums {
                display: flex;
                flex-wrap: wrap;
                gap: 14px;
                font-size: 12px;
                color: #475569;
            }

            .node-remark {
                margin-top: 4px;
                font-size: 12px;
                color: #64748b;
            }
        }
    }
}
</style>
