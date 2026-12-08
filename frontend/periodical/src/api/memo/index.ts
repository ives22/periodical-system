import request from '@/utils/request'

export interface UserMemoItem {
    id: number
    user_id: number
    title: string
    content: string
    is_pinned: number
    created_at: number
    updated_at: number
}

export interface ApiResponse<T = any> {
    code: number
    msg: string
    data: T
}

export const reqMemoList = (keyword = '') =>
    request.get<any, ApiResponse<UserMemoItem[]>>('/v1/memo/list', {
        params: keyword ? { keyword } : undefined,
    })

export const reqCreateMemo = (data: { title?: string; content?: string; is_pinned?: number }) =>
    request.post<any, ApiResponse<UserMemoItem>>('/v1/memo', data)

export const reqUpdateMemo = (
    id: number,
    data: { title?: string; content?: string; is_pinned?: number },
) => request.put<any, ApiResponse<UserMemoItem>>(`/v1/memo/${id}`, data)

export const reqDeleteMemo = (id: number) =>
    request.delete<any, ApiResponse<string>>(`/v1/memo/${id}`)
