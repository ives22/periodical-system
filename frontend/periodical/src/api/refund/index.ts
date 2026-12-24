import request from '@/utils/request'

export const REFUND_STATUS_PENDING = 0
export const REFUND_STATUS_REFUNDED = 1
export const REFUND_STATUS_REJECTED = 2

export type RefundChannel = 'wechat' | 'alipay' | 'bank' | 'other'

export interface RefundItem {
    id: number
    article_info: string
    refund_amount: number
    refund_channel: RefundChannel
    payee_name: string
    refund_account: string
    refund_reason: string
    remark: string
    status: number
    reject_reason: string
    submitter_id: number
    submitter_name: string
    processor_id: number
    processor_name: string
    refunded_at: number
    qrcode_file_name: string
    qrcode_file_ext: string
    qrcode_file_size: number
    has_qrcode: boolean
    qrcode2_file_name: string
    qrcode2_file_ext: string
    qrcode2_file_size: number
    has_qrcode2: boolean
    qrcode_count: number
    voucher_file_name: string
    voucher_file_ext: string
    voucher_file_size: number
    has_voucher: boolean
    created_at: number
    updated_at: number
}

export interface RefundSummary {
    pending_count: number
    refunded_count: number
    rejected_count: number
    month_total_amount: number
    month_total_count: number
}

export interface QueryRefundParams {
    page_number: number
    page_size: number
    keyword?: string
    status?: number | null
    refund_channel?: string
    submitter_name?: string
    created_start?: string
    created_end?: string
}

export interface QueryRefundResult {
    total: number
    items: RefundItem[]
    summary: RefundSummary
}

export interface SaveRefundFormData {
    article_info: string
    refund_amount: number
    refund_channel: RefundChannel
    payee_name: string
    refund_account: string
    refund_reason: string
    remark: string
    qrcode_file?: File | null
    qrcode_file_2?: File | null
    remove_qrcode?: boolean
    remove_qrcode2?: boolean
}

export interface ApiResponse<T = any> {
    code: number
    msg: string
    data: T
}

const buildRefundFormData = (data: SaveRefundFormData): FormData => {
    const fd = new FormData()
    fd.append('article_info', data.article_info)
    fd.append('refund_amount', String(data.refund_amount))
    fd.append('refund_channel', data.refund_channel)
    fd.append('payee_name', data.payee_name || '')
    fd.append('refund_account', data.refund_account || '')
    fd.append('refund_reason', data.refund_reason || '')
    fd.append('remark', data.remark || '')
    if (data.remove_qrcode) {
        fd.append('remove_qrcode', '1')
    }
    if (data.remove_qrcode2) {
        fd.append('remove_qrcode2', '1')
    }
    if (data.qrcode_file) {
        fd.append('qrcode_file', data.qrcode_file)
    }
    if (data.qrcode_file_2) {
        fd.append('qrcode_file_2', data.qrcode_file_2)
    }
    return fd
}

export const reqRefundList = (data: QueryRefundParams) =>
    request.post<any, ApiResponse<QueryRefundResult>>('/v1/refund/list', data)

export const reqRefundDetail = (id: number) =>
    request.get<any, ApiResponse<RefundItem>>(`/v1/refund/${id}`)

export const reqCreateRefund = (data: SaveRefundFormData) =>
    request.post<any, ApiResponse<RefundItem>>('/v1/refund', buildRefundFormData(data), {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000,
    })

export const reqUpdateRefund = (id: number, data: SaveRefundFormData) =>
    request.put<any, ApiResponse<RefundItem>>(`/v1/refund/${id}`, buildRefundFormData(data), {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000,
    })

export const reqUploadRefundVoucher = (
    id: number,
    file: File,
    options?: { refunded_at?: number; remark?: string },
) => {
    const fd = new FormData()
    fd.append('file', file)
    if (options?.refunded_at) {
        fd.append('refunded_at', String(options.refunded_at))
    }
    if (options?.remark !== undefined) {
        fd.append('remark', options.remark)
    }
    return request.post<any, ApiResponse<RefundItem>>(`/v1/refund/${id}/voucher`, fd, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000,
    })
}

export const reqRejectRefund = (id: number, reason: string) =>
    request.post<any, ApiResponse<RefundItem>>(`/v1/refund/${id}/reject`, { reason })

export const reqDeleteRefund = (id: number) =>
    request.delete<any, ApiResponse<string>>(`/v1/refund/${id}`)

export type RefundFileKind = 'qrcode' | 'qrcode2' | 'voucher'

export const reqRefundFileBlob = async (
    id: number,
    kind: RefundFileKind,
    mode: 'preview' | 'download' = 'preview',
): Promise<Blob> => {
    const res: any = await request.get(`/v1/refund/${id}/file`, {
        params: { kind, mode },
        responseType: 'blob',
        timeout: 60000,
    })
    if (!(res instanceof Blob)) {
        throw new Error(res?.msg || '获取文件失败')
    }
    if (res.type && res.type.includes('application/json')) {
        const text = await res.text()
        try {
            const parsed = JSON.parse(text)
            throw new Error(parsed.msg || '获取文件失败')
        } catch (err: any) {
            throw new Error(err?.message || '获取文件失败')
        }
    }
    return res
}
