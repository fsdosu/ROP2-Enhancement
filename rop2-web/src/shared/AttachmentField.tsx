import { UploadOutlined } from '@ant-design/icons';
import { Button, Flex, Typography, Upload } from 'antd';
import { useEffect, useRef, useState } from 'react';
import { allowedFiles, Attachment, isAttachment, uploadAttachment } from '../api/attachment';
import { message } from '../App';

type Props = {
  formId?: number;
  questionId: number;
  value: unknown;
  onChange: (value?: Attachment) => void;
  onUploading?: (delta: number) => void;
};

export default function AttachmentField({ formId, questionId, value, onChange, onUploading }: Props) {
  const [busy, setBusy] = useState(false);
  const request = useRef<AbortController>();
  const uploaded = isAttachment(value) ? value : undefined;

  useEffect(() => () => request.current?.abort(), [formId, questionId]);

  async function upload(file: File) {
    if (!formId || request.current) return;
    const controller = new AbortController();
    request.current = controller;
    setBusy(true);
    onUploading?.(1);
    try {
      const result = await uploadAttachment(formId, questionId, file, controller.signal);
      if (!controller.signal.aborted) onChange(result);
    } catch (error) {
      if (!controller.signal.aborted) message.error(error instanceof Error ? error.message : '上传失败，请重试');
    } finally {
      request.current = undefined;
      setBusy(false);
      onUploading?.(-1);
    }
  }

  return (
    <Flex vertical gap={6}>
      <Flex align="center" wrap="wrap" gap="small">
        {uploaded && <Typography.Text style={{ overflowWrap: 'anywhere' }}>{uploaded.name}</Typography.Text>}
        <Upload
          accept={allowedFiles}
          maxCount={1}
          showUploadList={false}
          disabled={!formId || busy}
          beforeUpload={(file) => {
            void upload(file);
            return Upload.LIST_IGNORE;
          }}
        >
          <Button icon={<UploadOutlined />} loading={busy} disabled={!formId}>
            {busy ? '上传中…' : uploaded ? '重新上传' : '选择文件'}
          </Button>
        </Upload>
        {uploaded && (
          <Button type="link" danger disabled={busy} onClick={() => onChange()}>
            删除
          </Button>
        )}
      </Flex>
      <Typography.Text type="secondary">支持 PDF / 图片 / Word / PPT / ZIP，不超过 10MB；网页或大视频建议直接提交链接</Typography.Text>
    </Flex>
  );
}
