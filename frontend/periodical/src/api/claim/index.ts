import request from '@/utils/request'

export const CLAIM_TYPE_CLAIM = 'claim'
export const CLAIM_TYPE_TRANSFER = 'transfer'
export const CLAIM_TYPE_WITHDRAW = 'withdraw'

export const CLAIM_CONFIRM_PENDING = 0
export const CLAIM_CONFIRM_LOCKED = 1

export interface ClaimRecord {
    id: number
    record_type: 'claim' | 'transfer' | 'withdraw'
    root_id: number
    parent_id: number
    article_info: string
    biz_date: string
    biz_month: string
    deal_price: number
    cost: number
    refund_amount: number
    extra_loss: number
    orig_deal_price: number
    orig_cost: number
    orig_profit: number
    orig_biz_month: string
    deal_delta: number
    cost_delta: number
    profit: number
    is_manual_profit: number
    latest_status: 'normal' | 'transferred' | 'withdrawn'
    confirm_status: number
    remark: string
    submitter_id: number
    submitter_name: string
    confirmer_id: number
    confirmer_name: string
    confirmed_at: number
    created_at: number
    updated_at: number
    has_children?: boolean
}

export interface ClaimSummary {
    biz_month: string
    total_count: number
    claim_count: number
    transfer_count: number
    withdraw_count: number
    net_deal_amount: number
    net_cost_amount: number
    net_profit_amount: number
    pending_confirm_count: number
    confirmed_count: number
}

export interface ClaimListParams {
    page_number: number
    page_size: number
    biz_month?: string
    keyword?: string
    record_type?: string
    submitter_name?: string
    confirm_status?: number | null
}

export interface ClaimDetailData {
    item: ClaimRecord
    chain: ClaimRecord[]
    chain_deal_total: number
    chain_cost_total: number
    chain_profit_total: number
}

export interface ClaimLinkOption {
    id: number
    root_id: number
    record_type: string
    article_info: string
    biz_date: string
    biz_month: string
    submitter_name: string
    chain_deal_total: number
    chain_cost_total: number
    chain_profit_total: number
}

export interface SubmitterStatItem {
    submitter_id: number
    submitter_name: string
    total_count: number
    claim_count: number
    transfer_count: number
    withdraw_count: number
    net_deal_amount: number
    net_cost_amount: number
    net_profit_amount: number
    confirmed_count: number
}

export interface ClaimFormPayload {
    record_type?: 'claim' | 'transfer' | 'withdraw'
    parent_id?: number
    article_info: string
    biz_date: string
    deal_price: number
    cost: number
    refund_amount?: number
    extra_loss?: number
    orig_deal_price?: number
    orig_cost?: number
    orig_biz_month?: string
    is_manual_profit?: boolean
    manual_profit?: number
    remark?: string
}

export const reqClaimList = (data: ClaimListParams) => {
    return request.post<any, { code: number; msg: string; data: { total: number; items: ClaimRecord[]; summary: ClaimSummary } }>(
        '/v1/claim/list',
        data,
    )
}

export const reqClaimDetail = (id: number) => {
    return request.get<any, { code: number; msg: string; data: ClaimDetailData }>(`/v1/claim/${id}`)
}

export const reqClaimLinkOptions = (keyword = '') => {
    return request.get<any, { code: number; msg: string; data: ClaimLinkOption[] }>('/v1/claim/options', {
        params: { keyword },
    })
}

export const reqClaimSubmitterStats = (bizMonth = '') => {
    return request.get<any, { code: number; msg: string; data: SubmitterStatItem[] }>('/v1/claim/stats/submitters', {
        params: { biz_month: bizMonth },
    })
}

export const reqCreateClaim = (data: ClaimFormPayload) => {
    return request.post<any, { code: number; msg: string; data: ClaimRecord }>('/v1/claim', data)
}

export const reqUpdateClaim = (id: number, data: ClaimFormPayload) => {
    return request.put<any, { code: number; msg: string; data: ClaimRecord }>(`/v1/claim/${id}`, data)
}

export const reqConfirmClaim = (id: number, confirmStatus: number) => {
    return request.post<any, { code: number; msg: string; data: ClaimRecord }>(`/v1/claim/${id}/confirm`, {
        confirm_status: confirmStatus,
    })
}

export const reqBatchConfirmClaims = (ids: number[], confirmStatus: number) => {
    return request.post<any, { code: number; msg: string; data: { affected: number } }>('/v1/claim/batch-confirm', {
        ids,
        confirm_status: confirmStatus,
    })
}

export const reqDeleteClaim = (id: number) => {
    return request.delete<any, { code: number; msg: string; data: { id: number } }>(`/v1/claim/${id}`)
}

export const reqExportClaimsCSV = (params: Omit<ClaimListParams, 'page_number' | 'page_size'>) => {
    return request.get<any, Blob>('/v1/claim/export', {
        params,
        responseType: 'blob',
        timeout: 60000,
    })
}
