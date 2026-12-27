import { Alert, Button, Card, Dropdown, Empty, Flex, message, Space, Typography } from 'antd';
import { useNavigate, useParams } from 'react-router-dom';
import { useData } from '../../api/useData';
import { getApi } from '../../api/core';
import { ResultDetail, setIntents } from '../../api/result';
import dayjs from 'dayjs';
import { formatPeriod, Interview } from './InterviewList';
import InterviewForm from './InterviewForm';
import { FormIdContext, useForm } from '../shared/useForm';
import { useOrgFromContext } from '../shared/useOrg';
import { ResultContent, formatAnswer, formatQuestionTitle } from '../shared/ResultDisplay';
import { ArrowLeftOutlined, DownOutlined } from '@ant-design/icons';
import { useEffect, useRef, useState } from 'react';
import { addInterviewSchedule, deleteInterviewSchedule } from '../../api/interview';
import { num } from '../../utils';
import { showModal, TempInput } from '../../shared/LightComponent';
import { getNextStep, getStepLabel } from '../result/ResultOverview';
import { InterviewInfo } from './InterviewInfo';
import { downloadBlob, toCsv } from '../../exportUtils';
import ScheduleNoteEditor from './ScheduleNoteEditor';
import './ScheduleList.scss';

type Session = Interview & { form: number };

export default function ScheduleList() {
  const { interviewId } = useParams();
  const [interview, loading, refresh] = useData<Session | null>(
    '/interview/detail',
    async (resp) => {
      if (!resp.ok) return null;
      const obj = await resp.json();
      return { ...obj, startAt: dayjs(obj.startAt), endAt: dayjs(obj.endAt) };
    },
    null,
    { id: interviewId },
    [interviewId]
  );
  if (loading && !interview) return <Card loading />;
  if (!interview || interview.id !== num(interviewId)) return <Alert type="error" message="未找到该场面试" />;

  // 直接打开详情链接时，使用面试所属表单，避免读取浏览器上次选中的其他表单。
  return (
    <FormIdContext.Provider value={interview.form}>
      <InterviewRoster key={interview.id} interview={interview} refresh={refresh} />
    </FormIdContext.Provider>
  );
}

type ScheduleData = { schedules: { id: number; zjuId: string; note: string }[]; canEdit: boolean };
type Roster = ScheduleData & { ids: string[]; results: Map<string, ResultDetail> };

async function loadRoster(interviewId: number, formId: number, signal: AbortSignal): Promise<Roster> {
  const schedule = await getApi('/interview/schedule', { id: interviewId, withNotes: true }, { signal });
  if (!schedule.ok) throw new Error('面试名单加载失败');
  const { schedules, canEdit }: ScheduleData = await schedule.json();
  const ids = schedules.map((item) => item.zjuId);
  const results = new Map<string, ResultDetail>();
  // 分批请求，避免大场次的学号列表超出 URL 长度限制。展示和导出均按原名单顺序。
  for (let i = 0; i < ids.length; i += 100) {
    const target = ids.slice(i, i + 100).join(',');
    const response = await getApi('/result', { formId, target }, { signal });
    if (!response.ok) throw new Error('报名表加载失败');
    for (const row of await response.json()) {
      results.set(row.zjuId, { ...row, content: JSON.parse(row.content) });
    }
  }
  return { ids, results, schedules, canEdit };
}

function InterviewRoster({ interview, refresh }: { interview: Session; refresh: () => void }) {
  const [editing, setEditing] = useState(false);
  const { step, depart } = interview;
  const [form, formLoading] = useForm();
  const [{ departs }] = useOrgFromContext(true);
  const navigate = useNavigate();
  const [roster, setRoster] = useState<Roster>();
  const [failed, setFailed] = useState(false);
  const [revision, setRevision] = useState(0);
  const reload = () => setRevision((n) => n + 1);
  const [selected, setSelected] = useState<string>();
  const sheets = useRef(new Map<string, HTMLDivElement>());

  useEffect(() => {
    const controller = new AbortController();
    setFailed(false);
    setRoster(undefined);
    loadRoster(interview.id, interview.form, controller.signal).then(
      (data) => {
        if (!controller.signal.aborted) setRoster(data);
      },
      () => {
        if (!controller.signal.aborted) setFailed(true);
      }
    );
    return () => controller.abort();
  }, [interview.id, interview.form, revision]);

  if (failed) return <Alert type="error" message="面试名单或报名表加载失败" action={<Button onClick={reload}>重试</Button>} />;
  if (!roster || formLoading) return <Card loading />;
  const { ids: scheduledIds, results } = roster;
  const activeId = selected && scheduledIds.includes(selected) ? selected : scheduledIds[0];
  const complete = scheduledIds.every((id) => results.has(id));

  function exportToCSV() {
    const questions = form.children.flatMap((group) => group.children.map((question) => ({ group, question })));
    const header = ['姓名', '学号', '手机号', ...questions.map(({ group, question }) => formatQuestionTitle(group, question))];
    const rows = scheduledIds.map((id) => {
      const { name, zjuId, phone, content } = results.get(id)!;
      return [name, zjuId, phone, ...questions.map(({ question }) => formatAnswer(question, content[question.id], departs))];
    });
    // 防止表格软件将候选人填写的文本当作公式执行。
    const cells = [header, ...rows].map((row) => row.map((s) => (/^\s*[=+@-]/.test(s) ? "'" + s : s)));
    const blob = new Blob(['\uFEFF', toCsv(cells)], { type: 'text/csv;charset=utf-8' });
    downloadBlob(blob, `ROP报名表-${getStepLabel(step)}面试-${interview.startAt.format('YYYYMMDD_HHmm')}-${interview.id}.csv`);
  }

  return (
    <div className="interview-roster">
      <aside className="candidate-index" aria-label="候选人索引">
        <Typography.Text strong>候选人索引</Typography.Text>
        {scheduledIds.map((id) => (
          <div className="candidate-row" key={id}>
            <button
              type="button"
              className="candidate-link"
              aria-current={activeId === id ? 'true' : undefined}
              title={`${results.get(id)?.name ?? ''} ${id}`}
              onClick={() => {
                setSelected(id);
                sheets.current.get(id)?.scrollIntoView({ behavior: 'smooth', block: 'start', inline: 'nearest' });
              }}
            >
              {results.get(id)?.name || id}
            </button>
            <AdvanceButton interview={interview} zjuId={id} />
          </div>
        ))}
      </aside>
      <div className="interview-sheets">
        <Card>
          <Flex vertical gap="small">
            <Space>
              <Button onClick={() => navigate('/console/interview')} icon={<ArrowLeftOutlined />} type="link">
                返回
              </Button>
              {roster.canEdit && <Button onClick={() => setEditing(true)}>修改面试</Button>}
            </Space>
            {editing && (
              <InterviewForm
                formId={interview.form}
                step={step}
                interview={{ ...interview, usedCapacity: scheduledIds.length }}
                onCancel={() => setEditing(false)}
                onSaved={() => {
                  setEditing(false);
                  refresh();
                }}
              />
            )}
            <div>面试时间：{formatPeriod(interview.startAt, interview.endAt)}</div>
            <InterviewInfo interview={{ ...interview, usedCapacity: scheduledIds.length }} departs={departs} showUsedCapacity />
            <Space>
              <Button type="primary" disabled={!scheduledIds.length || !complete} onClick={exportToCSV}>
                导出表格
              </Button>
            </Space>
            <Space>
              <Button
                onClick={() => {
                  const vref = { value: '' };
                  showModal({
                    title: '添加面试者',
                    content: (
                      <Flex gap="small" vertical>
                        输入要添加的面试者学号：
                        <TempInput inputMode="numeric" maxLength={10} showCount vref={vref} />
                        <Typography.Text>
                          面试者须有
                          <Typography.Text strong>{departs.find((d) => d.id === depart)?.name ?? `未知部门 (ID: ${depart})`}</Typography.Text>
                          的志愿，且该志愿处于
                          <Typography.Text strong>{getStepLabel(step)}</Typography.Text>
                          中。
                        </Typography.Text>
                        <Typography.Text>如果同阶段同部门下已有另一面试报名，将取消该面试报名，并添加此场面试报名。</Typography.Text>
                        <Typography.Text>管理员添加面试者时，不受面试冻结和人数限制。</Typography.Text>
                      </Flex>
                    ),
                    async onConfirm() {
                      if (!vref.value) {
                        message.error('面试者学号不能为空');
                        return false;
                      }
                      await addInterviewSchedule(interview.id, vref.value).msgSuccess('添加面试安排成功');
                      reload();
                    },
                  });
                }}
              >
                添加面试者
              </Button>
              <Dropdown
                menu={{
                  items: scheduledIds.map((zjuId) => {
                    return {
                      key: zjuId,
                      label: zjuId,
                      onClick() {
                        showModal({
                          title: '确认删除',
                          content: `你确认要删除学号为${zjuId}的面试者吗`,
                          async onConfirm() {
                            await deleteInterviewSchedule(interview.id, zjuId).msgSuccess('已移除该面试报名');
                            reload();
                          },
                        });
                      },
                    };
                  }),
                }}
              >
                <Button>
                  <Space>
                    删除面试者
                    <DownOutlined />
                  </Space>
                </Button>
              </Dropdown>
            </Space>
            {!complete && <Alert type="warning" message="部分报名表缺失，暂时无法导出完整名单" action={<Button onClick={reload}>重试</Button>} />}
            {!scheduledIds.length && <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无面试者" />}
            <Flex vertical gap="large">
              {roster.schedules.map(({ id: scheduleId, zjuId: id, note }) => {
                const result = results.get(id);
                return (
                  <div
                    className="candidate-sheet"
                    key={scheduleId}
                    ref={(node) => {
                      if (node) sheets.current.set(id, node);
                      else sheets.current.delete(id);
                    }}
                  >
                    {result ? <ResultContent form={form} result={result} departs={departs} /> : <Alert type="warning" message={`未找到学号 ${id} 的报名表`} />}
                    <ScheduleNoteEditor
                      interviewId={interview.id}
                      scheduleId={scheduleId}
                      name={result?.name || id}
                      initialNote={note}
                      canEdit={roster.canEdit}
                    />
                  </div>
                );
              })}
            </Flex>
          </Flex>
        </Card>
      </div>
    </div>
  );
}

function AdvanceButton({ interview, zjuId }: { interview: Session; zjuId: string }) {
  const [busy, setBusy] = useState(false);
  const [advanced, setAdvanced] = useState(false);
  async function advance() {
    const { form: formId, depart, step } = interview;
    setBusy(true);
    try {
      // 面试记录会保留已晋级或已拒绝的学生。只推进本场、当前阶段对应的志愿。
      const filter = '^' + zjuId.replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + '$';
      const response = await getApi('/result/intents', { formId, depart, step, filter, offset: 0, limit: 10 });
      if (!response.ok) throw new Error();
      const { intents }: { intents: { id: number; zjuId: string; depart: number; interviewTime?: string }[] } = await response.json();
      const intent = intents.find(
        (item) => item.zjuId === zjuId && item.depart === depart && item.interviewTime && interview.startAt.isSame(item.interviewTime)
      );
      if (!intent) {
        message.warning('该志愿已不在本场面试或当前阶段，未更改状态');
        return;
      }
      const next = getNextStep(step);
      const { code, message: error } = await setIntents(formId, [intent.id], next);
      if (!code && !error) {
        setAdvanced(true);
        message.success(`${zjuId} 已更新为「${getStepLabel(next)}」`);
      }
    } catch {
      message.error('更新阶段失败，请刷新后重试');
    } finally {
      setBusy(false);
    }
  }
  return (
    <Button
      size="small"
      loading={busy}
      disabled={advanced}
      onClick={(event) => {
        event.stopPropagation();
        advance();
      }}
    >
      {advanced ? getStepLabel(getNextStep(interview.step)) : '下一阶段'}
    </Button>
  );
}
