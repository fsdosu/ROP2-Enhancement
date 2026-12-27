import { Alert, DatePicker, Form, Input, InputNumber, Modal, Radio } from 'antd';
import dayjs, { Dayjs } from 'dayjs';
import { useState } from 'react';
import { message } from '../../App';
import { useData } from '../../api/useData';
import { saveInterview } from '../../api/interview';
import { getStepLabel } from '../result/ResultOverview';
import { useOrgFromContext } from '../shared/useOrg';
import type { Interview } from './InterviewList';

type Props = {
  formId: number;
  step: number;
  defaultDepart?: number;
  interview?: Interview;
  onCancel: () => void;
  onSaved: () => void;
};

type Values = {
  depart: number;
  capacity: number;
  location: string;
  startAt: Dayjs;
  duration: number;
  comment?: string;
};

export default function InterviewForm({ formId, step, defaultDepart, interview, onCancel, onSaved }: Props) {
  const [{ departs }] = useOrgFromContext(true);
  const [form] = Form.useForm<Values>();
  const [saving, setSaving] = useState(false);
  // 列表可能已打开一段时间。弹窗打开时再核对报名人数，保存时后端还会重新检查。
  const [booked] = useData<number>(
    '/interview/schedule',
    async (response) => (response.ok ? ((await response.json())?.length ?? 0) : (interview?.usedCapacity ?? 0)),
    interview?.usedCapacity ?? 0,
    { id: interview?.id },
    [interview?.id],
    !!interview
  );
  const initialValues = {
    depart: interview?.depart ?? defaultDepart,
    capacity: interview?.capacity ?? 5,
    location: interview?.location ?? '',
    startAt: interview?.startAt ?? dayjs().add(1, 'hour').startOf('hour'),
    duration: interview ? interview.endAt.diff(interview.startAt, 'minute') : 60,
    comment: interview?.comment ?? '',
  };

  async function submit(values: Values) {
    if (saving) return;
    setSaving(true);
    try {
      const { depart, capacity, location, startAt, duration, comment } = values;
      const endAt = interview && duration === initialValues.duration && startAt.isSame(interview.startAt) ? interview.endAt : startAt.add(duration, 'minute');
      await saveInterview(interview ? { id: interview.id } : { formId, step }, {
        depart,
        capacity,
        location: location.trim(),
        startAt,
        endAt,
        comment: comment?.trim() || (interview ? '' : undefined),
      });
    } catch (error) {
      message.error(error instanceof Error ? error.message : '保存面试失败，请重试');
      setSaving(false);
      return;
    }
    message.success(interview ? '修改面试成功' : '新建面试成功');
    onSaved();
    if (typeof BroadcastChannel !== 'undefined') {
      const channel = new BroadcastChannel('rop-interviews');
      channel.postMessage(formId);
      channel.close();
    }
  }

  return (
    <Modal
      open
      title={interview ? '修改面试' : '新建面试'}
      okText={interview ? '保存' : '确定'}
      cancelText="取消"
      onOk={form.submit}
      confirmLoading={saving}
      onCancel={onCancel}
      closable={!saving}
      maskClosable={!saving}
      keyboard={!saving}
      cancelButtonProps={{ disabled: saving }}
    >
      {booked > 0 && <Alert type="warning" showIcon message={`已有 ${booked} 人报名，修改时间或地点后请记得重新通知已报名候选人。`} />}
      <Form form={form} initialValues={initialValues} onFinish={submit} disabled={saving} labelCol={{ flex: '120px' }} style={{ marginTop: 20 }}>
        <Form.Item label="阶段">{getStepLabel(step)}</Form.Item>
        <Form.Item label="部门" name="depart" rules={[{ required: true, message: '请选择面试部门' }]} extra={booked > 0 ? '已有报名，不能更换部门' : undefined}>
          <Radio.Group disabled={saving || booked > 0} options={departs.map(({ id, name }) => ({ label: name, value: id }))} />
        </Form.Item>
        <Form.Item
          label="容量"
          name="capacity"
          rules={[
            { required: true, type: 'integer', min: 1, max: 100, message: '容量必须为 1 到 100 之间的整数' },
            { type: 'number', min: booked, message: `容量不能小于当前已报名人数（已报名 ${booked} 人）` },
          ]}
        >
          <InputNumber style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item
          label="地点"
          name="location"
          rules={[
            { required: true, whitespace: true, message: '地点不能为空' },
            { max: 50, message: '地点不能超过 50 字' },
          ]}
        >
          <Input />
        </Form.Item>
        <Form.Item label="开始时间" name="startAt" rules={[{ required: true, message: '请选择开始时间' }]}>
          <DatePicker
            style={{ width: '100%' }}
            showTime={{ format: 'HH:mm', minuteStep: 5 }}
            format="YYYY.MM.DD HH:mm"
            minDate={interview ? undefined : dayjs().subtract(7, 'day')}
            maxDate={interview ? undefined : dayjs().add(3, 'month')}
          />
        </Form.Item>
        <Form.Item
          label="持续时间(分钟)"
          name="duration"
          rules={[{ required: true, type: 'integer', min: 0, max: 999, message: '持续时间应为 0 到 999 的整数，结束时间不能早于开始时间' }]}
        >
          <InputNumber style={{ width: '100%' }} />
        </Form.Item>
        <Form.Item label="备注" name="comment">
          <Input.TextArea rows={2} placeholder="候选人可见的注意事项，可留空" />
        </Form.Item>
      </Form>
    </Modal>
  );
}
