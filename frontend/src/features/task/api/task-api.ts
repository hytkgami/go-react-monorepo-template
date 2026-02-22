import { request } from '@/shared/api/client';
import type { Task } from '../types';

export function listTasks(): Promise<Task[]> {
  return request<Task[]>('/api/tasks');
}

export function createTask(title: string): Promise<Task> {
  return request<Task>('/api/tasks', {
    method: 'POST',
    body: JSON.stringify({ title }),
  });
}
