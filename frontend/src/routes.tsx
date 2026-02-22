import type { RouteObject } from 'react-router-dom';
import { TaskListPage } from '@/features/task/components/TaskListPage';

export const routes: RouteObject[] = [
  {
    path: '/',
    Component: TaskListPage,
  },
];
