import { Button, Input } from 'antd';
import { useCallback, useEffect, useRef, useState } from 'react';
import { postApi } from '../../api/core';

type Props = {
  interviewId: number;
  scheduleId: number;
  name: string;
  initialNote: string;
  canEdit: boolean;
};

export default function ScheduleNoteEditor({ interviewId, scheduleId, name, initialNote, canEdit }: Props) {
  const [value, setValue] = useState(initialNote);
  const [status, setStatus] = useState<'' | '待保存' | '保存中…' | '已保存' | '保存失败'>('');
  const timer = useRef<number>();
  const pending = useRef<string>();
  const saving = useRef(false);

  const flush = useCallback(async () => {
    window.clearTimeout(timer.current);
    timer.current = undefined;
    if (saving.current || pending.current === undefined) return;
    saving.current = true;
    // 同一条报名记录每次只发一个请求。保存期间继续输入时，只需补交最新内容。
    try {
      while (pending.current !== undefined && timer.current === undefined) {
        const note = pending.current;
        pending.current = undefined;
        setStatus('保存中…');
        try {
          const response = await postApi('/interview/schedule/note', { id: interviewId, scheduleId, note }, { keepalive: true });
          if (!response.ok || (await response.json()).code !== 0) throw new Error();
          if (pending.current === undefined) setStatus('已保存');
        } catch {
          if (pending.current === undefined) {
            pending.current = note;
            setStatus('保存失败');
            break;
          }
        }
      }
    } finally {
      saving.current = false;
    }
  }, [interviewId, scheduleId]);

  useEffect(() => {
    window.addEventListener('pagehide', flush);
    return () => {
      window.removeEventListener('pagehide', flush);
      void flush();
    };
  }, [flush]);

  return (
    <aside className="schedule-note">
      <div className="note-heading">
        <strong>备注</strong>
        <span role="status">
          {canEdit ? status : '只读'}
          {status === '保存失败' && (
            <Button size="small" type="link" danger onClick={flush}>
              重试
            </Button>
          )}
        </span>
      </div>
      <Input.TextArea
        aria-label={`${name}的面试备注`}
        placeholder={canEdit ? '记录面试表现…' : '暂无备注'}
        readOnly={!canEdit}
        value={value}
        maxLength={16000}
        status={status === '保存失败' ? 'error' : undefined}
        onChange={(event) => {
          const text = event.target.value;
          setValue(text);
          pending.current = text;
          setStatus('待保存');
          window.clearTimeout(timer.current);
          timer.current = window.setTimeout(flush, 600);
        }}
        onBlur={flush}
      />
    </aside>
  );
}
