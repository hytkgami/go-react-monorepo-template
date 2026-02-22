import { HttpResponse, http } from 'msw';

export const handlers = [
  http.get('http://localhost:8080/api/tasks', () => {
    return HttpResponse.json([
      {
        id: '00000000-0000-0000-0000-000000000001',
        title: 'Sample Task',
        status: 'pending',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      },
    ]);
  }),
  http.post('http://localhost:8080/api/tasks', async ({ request }) => {
    const body = (await request.json()) as { title: string };
    return HttpResponse.json(
      {
        id: '00000000-0000-0000-0000-000000000002',
        title: body.title,
        status: 'pending',
        created_at: '2024-01-01T00:00:00Z',
        updated_at: '2024-01-01T00:00:00Z',
      },
      { status: 201 },
    );
  }),
];
