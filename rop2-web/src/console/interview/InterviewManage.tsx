import { Alert, Button, Card, Checkbox, Flex, Space, Tabs, Typography } from 'antd';
import { useState } from 'react';
import InterviewForm from './InterviewForm';
import { PlusOutlined } from '@ant-design/icons';
import { getStepLabel } from '../result/ResultOverview';
import { useFilterDeparts, FilterDepartsComponent } from '../shared/FilterDeparts';
import InterviewList, { Interview } from './InterviewList';
import dayjs from 'dayjs';
import { message } from '../../App';
import { showModal } from '../../shared/LightComponent';
import { useData } from '../../api/useData';
import { useForm } from '../shared/useForm';
import { basename, num, useStoredState } from '../../utils';
import { useNavigate } from 'react-router-dom';
import CopyZone from '../../shared/CopyZone';
import { deleteInterview, freezeInterview } from '../../api/interview';

export const stepsWithInterview = [1, 2] as const;
export default function InterviewManage() {
  const navigate = useNavigate();
  const [
    filterDeparts,
    setFilterDeparts,
    {
      departs,
      org: { name: orgName },
    },
    orgInfoLoading,
  ] = useFilterDeparts();
  const [form] = useForm();
  const formId = form.id;
  const [step, setStep] = useStoredState(1, 'interviewStep');
  const [editor, setEditor] = useState<Interview | 'new'>();
  const [interviews, , reload] = useData<Interview[]>(
    '/interview',
    async (resp) => {
      const value = await resp.json();
      return value.map((iv: any) => {
        return { ...iv, startAt: dayjs(iv.startAt), endAt: dayjs(iv.endAt) };
      });
    },
    [],
    { formId, step, depart: filterDeparts.join(',') },
    [formId, step, filterDeparts, orgInfoLoading],
    !orgInfoLoading && formId > 0 && filterDeparts.length > 0
  );
  const [showEndedInterviews, setShowEndedInterviews] = useStoredState(false, 'showEndedInterviews');
  //还未结束的面试
  const interviewsNotEnded = interviews.filter((iv) => iv.endAt.isAfter(dayjs()));
  return (
    <Card>
      <Flex vertical gap="middle">
        <Typography.Text>
          候选人选择面试链接：
          <CopyZone inline text={`${location.origin}${basename}/status/${formId}`} />
        </Typography.Text>
        <FilterDepartsComponent {...{ filterDeparts, setFilterDeparts }} />
        {filterDeparts.length > 1 && <Alert showIcon type="warning" message={`您正在查看来自多个部门的面试(已选中 ${filterDeparts.length} 个部门)。`} />}
        {filterDeparts.length === 0 && <Alert showIcon type="error" message="您没有选择任何部门，请先选择至少一个部门。" />}
        <Tabs
          centered
          activeKey={String(step)}
          onChange={(k) => setStep(num(k, 1))}
          items={stepsWithInterview.map((s) => {
            return {
              label: getStepLabel(s),
              key: String(s),
            };
          })}
        ></Tabs>
        <Flex vertical gap="small">
          {editor && (
            <InterviewForm
              formId={formId}
              step={editor === 'new' ? step : editor.step}
              defaultDepart={filterDeparts.length === 1 ? filterDeparts[0] : undefined}
              interview={editor === 'new' ? undefined : editor}
              onCancel={() => setEditor(undefined)}
              onSaved={() => {
                setEditor(undefined);
                reload();
              }}
            />
          )}
          <Space>
            <Button icon={<PlusOutlined />} type="primary" onClick={() => setEditor('new')}>
              新建面试
            </Button>
            <Checkbox checked={showEndedInterviews} onChange={({ target: { checked: v } }) => setShowEndedInterviews(v)}>
              显示已结束面试 ({interviews.length - interviewsNotEnded.length} 项)
            </Checkbox>
          </Space>
          <InterviewList
            interviews={!filterDeparts.length ? [] : showEndedInterviews ? interviews : interviewsNotEnded}
            departs={departs}
            orgName={orgName}
            links={[
              {
                label: '查看报名表',
                onClick(curInterview) {
                  navigate(`/console/interview/schedule/${curInterview.id}`);
                },
              },
              {
                label: '修改',
                onClick: (iv) => setEditor(iv),
              },
              {
                label(curInterview) {
                  return curInterview.status === 20 ? '已冻结' : '冻结';
                },
                onClick(curInterview) {
                  showModal({
                    title: '冻结面试',
                    content: (
                      <Typography.Text>
                        确定要冻结这场面试吗？
                        <br />
                        冻结后将停止报名，已报名的候选人不受影响。
                        <br />
                        冻结后不可恢复。
                      </Typography.Text>
                    ),
                    async onConfirm() {
                      const { code } = await freezeInterview(curInterview.id);
                      if (!code) message.success('冻结面试成功');
                      reload();
                    },
                  });
                },
                disabled(curInterview) {
                  return curInterview.status === 20;
                },
              },
              {
                label: '删除',
                danger: true,
                onClick(curInterview) {
                  showModal({
                    title: '删除面试',
                    content: (
                      <Typography.Text>
                        确定要删除这场面试吗？
                        <br />
                        删除后，候选人需重新报名。在同一表单、部门和阶段重新报名时，系统会自动恢复各自已保存的私人评价。
                        <br />
                        原场次删除后无法恢复。
                      </Typography.Text>
                    ),
                    async onConfirm() {
                      const { code } = await deleteInterview(curInterview.id);
                      if (!code) message.success('删除面试成功');
                      reload();
                    },
                  });
                },
              },
            ]}
          />
        </Flex>
      </Flex>
    </Card>
  );
}
