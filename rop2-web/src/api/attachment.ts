import { getApi, postMultipart } from './core';
import { downloadBlob } from '../exportUtils';

export type Attachment = { id: string; name: string };
export const allowedFiles = '.pdf,.png,.jpg,.jpeg,.webp,.doc,.docx,.ppt,.pptx,.zip';
const unsupported = '不支持该文件格式，网页或大文件请改用链接提交';

export function isAttachment(value: unknown): value is Attachment {
  if (!value || typeof value !== 'object') return false;
  const { id, name } = value as Partial<Attachment>;
  return (
    typeof id === 'string' &&
    /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(id) &&
    typeof name === 'string' &&
    allowedFiles.split(',').includes(name.slice(name.lastIndexOf('.')).toLowerCase())
  );
}

export async function uploadAttachment(formId: number, questionId: number, file: File, signal: AbortSignal) {
  const i = file.name.lastIndexOf('.');
  if (i < 1 || !allowedFiles.split(',').includes(file.name.slice(i).toLowerCase())) throw new Error(unsupported);
  if (!file.size) throw new Error('不能上传空文件');
  if (file.size > 10 * 1024 * 1024) throw new Error('文件不能超过 10MB');
  const data = new FormData();
  data.append('file', file);
  const response = await postMultipart(`/applicant/attachment?formId=${formId}&questionId=${questionId}`, data, signal);
  const result = await response.json();
  if (!response.ok || !isAttachment(result)) throw new Error(result.message || '上传失败，请重试');
  return result;
}

export async function downloadAttachment(file: Attachment) {
  const response = await getApi('/result/attachment', { id: file.id });
  if (!response.ok || !response.headers.get('content-disposition')?.startsWith('attachment')) throw new Error('下载失败');
  downloadBlob(await response.blob(), file.name);
}
