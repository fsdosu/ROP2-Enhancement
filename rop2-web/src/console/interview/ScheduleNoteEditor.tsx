import { LockOutlined } from '@ant-design/icons';
import { Button, Input } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { postApi } from '../../api/core';

export const preferences = ['推荐', '待定', '不推荐'] as const;
export type Review = { note: string; preference: (typeof preferences)[number] | '' };
export type ReviewState = Review & { state: string };

type Props = {
  interviewId: number;
  scheduleId: number;
  name: string;
  account: string;
  onState: (id: number, state: ReviewState) => void;
  initial: Review;
  restored: boolean;
  canEdit: boolean;
};

export default function ScheduleNoteEditor({ interviewId, scheduleId, account, onState, name, initial, restored, canEdit }: Props) {
  const [review, setReview] = useState<Review>(initial);
  const { note: value, preference } = review;
  const [status, setStatus] = useState<'' | '待保存' | '保存中…' | '已保存' | '保存失败'>('');
  const timer = useRef<number>();
  const pending = useRef<Review>();
  const saving = useRef(false);

  const flush = useCallback(async () => {
    window.clearTimeout(timer.current);
    timer.current = undefined;
    if (saving.current || pending.current === undefined) return;
    saving.current = true;
    // 同一条报名记录每次只发一个请求。保存期间继续输入时，只需补交最新内容。
    try {
      while (pending.current !== undefined && timer.current === undefined) {
        const draft = pending.current;
        pending.current = undefined;
        setStatus('保存中…');
        try {
          const response = await postApi(
            '/interview/schedule/note',
            { id: interviewId, scheduleId, account, note: draft.note, preference: draft.preference },
            { keepalive: true }
          );
          if (!response.ok || (await response.json()).code !== 0) throw new Error();
          if (pending.current === undefined) setStatus('已保存');
        } catch {
          if (pending.current === undefined) {
            pending.current = draft;
            setStatus('保存失败');
            break;
          }
        }
      }
    } finally {
      saving.current = false;
    }
  }, [interviewId, scheduleId, account]);

  const indexState = status === '保存失败' ? status : status && status !== '已保存' ? '编辑中' : value.trim() ? '已备注' : '未备注';
  useEffect(() => {
    onState(scheduleId, { state: indexState, note: value, preference });
  }, [onState, scheduleId, indexState, value, preference]);

  useEffect(() => {
    window.addEventListener('pagehide', flush);
    return () => {
      window.removeEventListener('pagehide', flush);
      void flush();
    };
  }, [flush]);

  function change(next: Review, immediate = false) {
    setReview(next);
    pending.current = next;
    setStatus('待保存');
    window.clearTimeout(timer.current);
    if (immediate) void flush();
    else timer.current = window.setTimeout(flush, 600);
  }

  return (
    <aside className="schedule-note">
      <div className="note-heading">
        <strong>我的面试备注</strong>
        <span role="status">
          {canEdit ? status : '只读'}
          {status === '保存失败' && (
            <Button size="small" type="link" danger onClick={flush}>
              重试
            </Button>
          )}
        </span>
      </div>
      <div className="privacy-hint">
        <LockOutlined /> 仅自己可见
      </div>
      {restored && !status && (
        <div className="privacy-hint" role="status">
          已恢复你此前保存的评价
        </div>
      )}
      <div className="preference-options" role="group" aria-label={name + '的个人意向'}>
        {preferences.map((option) => (
          <button
            type="button"
            key={option}
            disabled={!canEdit}
            aria-pressed={preference === option}
            data-choice={option}
            title={preference === option ? '再次点击取消意向' : '仅自己可见，不影响晋级'}
            onClick={() => change({ note: value, preference: preference === option ? '' : option }, true)}
          >
            {option}
          </button>
        ))}
      </div>
      <Input.TextArea
        aria-label={`${name}的面试备注`}
        placeholder={canEdit ? '记录面试表现…' : '暂无备注'}
        readOnly={!canEdit}
        value={value}
        maxLength={16000}
        status={status === '保存失败' ? 'error' : undefined}
        onChange={(event) => change({ note: event.target.value, preference })}
        onBlur={flush}
      />
    </aside>
  );
}
