import request from '@/utils/request'

export const INVOICE_STATUS_PENDING = 0
export const INVOICE_STATUS_ISSUED = 1
export const INVOICE_STATUS_REJECTED = 2

export interface InvoiceItem {
    id: number
    title: string
    tax_number: string
    invoice_type: 'normal' | 'special'
    content: string
    amount: number
    tax_amount: number
    remark: string
    status: number
    reject_reason: string
    submitter_id: number
    submitter_name: string
    issuer_id: number
    issuer_name: string
    issued_at: number
    file_name: string
    file_ext: string
    file_size: number
    has_file: boolean
    created_at: number
    updated_at: number
}

export interface InvoiceSummary {
    pending_count: number
    issued_count: number
    rejected_count: number
    total_amount: number
    total_tax_amount: number
}

export interface QueryInvoiceParams {
    page_number: number
    page_size: number
    keyword?: string
    status?: number | null
    invoice_type?: string
    submitter_name?: string
    created_start?: string
    created_end?: string
    issued_start?: string
    issued_end?: string
}

export interface QueryInvoiceResult {
    total: number
    items: InvoiceItem[]
    summary: InvoiceSummary
}

export interface SaveInvoicePayload {
    title: string
    tax_number: string
    invoice_type: 'normal' | 'special'
    content: string
    amount: number
    tax_amount: number
    remark: string
}

export interface ApiResponse<T = any> {
    code: number
    msg: string
    data: T
}

export const reqInvoiceList = (data: QueryInvoiceParams) =>
    request.post<any, ApiResponse<QueryInvoiceResult>>('/v1/invoice/list', data)

export const reqInvoiceDetail = (id: number) =>
    request.get<any, ApiResponse<InvoiceItem>>(`/v1/invoice/${id}`)

export const reqCreateInvoice = (data: SaveInvoicePayload) =>
    request.post<any, ApiResponse<InvoiceItem>>('/v1/invoice', data)

export const reqUpdateInvoice = (id: number, data: SaveInvoicePayload) =>
    request.put<any, ApiResponse<InvoiceItem>>(`/v1/invoice/${id}`, data)

export const reqUploadInvoiceFile = (
    id: number,
    file: File,
    options?: { issued_at?: number; remark?: string },
) => {
    const formData = new FormData()
    formData.append('file', file)
    if (options?.issued_at) {
        formData.append('issued_at', String(options.issued_at))
    }
    if (options?.remark !== undefined) {
        formData.append('remark', options.remark)
    }
    return request.post<any, ApiResponse<InvoiceItem>>(`/v1/invoice/${id}/upload`, formData, {
        headers: { 'Content-Type': 'multipart/form-data' },
        timeout: 60000,
    })
}

export const reqRejectInvoice = (id: number, reason: string) =>
    request.post<any, ApiResponse<InvoiceItem>>(`/v1/invoice/${id}/reject`, { reason })

export const reqDeleteInvoice = (id: number) =>
    request.delete<any, ApiResponse<string>>(`/v1/invoice/${id}`)

/**
 * 鉴权拉取发票文件 Blob（支持在线预览与附件下载）
 */
export const reqInvoiceFileBlob = async (
    id: number,
    mode: 'preview' | 'download' = 'preview',
): Promise<Blob> => {
    const res: any = await request.get(`/v1/invoice/${id}/file`, {
        params: { mode },
        responseType: 'blob',
        timeout: 60000,
    })
    if (!(res instanceof Blob)) {
        throw new Error(res?.msg || '获取发票文件失败')
    }
    if (res.type && res.type.includes('application/json')) {
        const text = await res.text()
        try {
            const parsed = JSON.parse(text)
            throw new Error(parsed.msg || '获取发票文件失败')
        } catch (err: any) {
            throw new Error(err?.message || '获取发票文件失败')
        }
    }
    return res
}
