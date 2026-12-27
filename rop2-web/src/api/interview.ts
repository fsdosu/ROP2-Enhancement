/**面试相关API(管理面试/面试报名) */

import { Dayjs } from 'dayjs';
import { StepType } from '../console/result/ResultOverview';
import { pkgPost, postApi } from './core';

type InterviewFields = {
  depart: number;
  capacity: number;
  location: string;
  startAt: Dayjs;
  endAt: Dayjs;
  comment?: string;
};

export async function saveInterview(target: { id: number } | { formId: number; step: StepType }, fields: InterviewFields) {
  const response = await postApi('id' in target ? '/interview/edit' : '/interview/add', { ...target, ...fields });
  const result = await response.json();
  if (!response.ok || result.code !== 0) throw new Error(result.message || '保存面试失败');
}

export function freezeInterview(interviewId: number) {
  return pkgPost('/interview/freeze', { id: interviewId });
}

export function deleteInterview(interviewId: number) {
  return pkgPost('/interview/delete', { id: interviewId });
}

export function deleteInterviewSchedule(interviewId: number, zjuId: string) {
  return pkgPost('/interview/schedule/delete', { id: interviewId, zjuId });
}

export function addInterviewSchedule(interviewId: number, zjuId: string) {
  return pkgPost('/interview/schedule/add', { id: interviewId, zjuId });
}
