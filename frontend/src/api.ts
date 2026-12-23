// Thin client for the Go backend (HTTP + JSON, session cookie auth).

export interface User {
  id: number;
  username: string;
  role: 'admin' | 'trainee';
}

export interface Progress {
  watchedDemo: boolean;
  completedPractice: boolean;
  attempts: number;
  errors: number;
  lastStep: number;
  updatedAt?: string;
}

export interface Topic {
  id: number;
  slug: string;
  title: string;
  description: string;
  group: string;
  icon: string;
  sortOrder: number;
  isPublished: boolean;
  stepCount: number;
  progress: Progress | null;
}

export interface Step {
  id: number;
  topicId: number;
  sortOrder: number;
  title: string;
  instruction: string;
  narrationText: string;
  audioFileId: number | null;
  imageFileId: number | null;
  target: Record<string, unknown>;
}

export interface ProgressReport {
  watchedDemo?: boolean;
  completedPractice?: boolean;
  attemptsDelta?: number;
  errorsDelta?: number;
  lastStep?: number;
}

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: 'same-origin',
    headers: { 'Content-Type': 'application/json' },
    ...init,
  });
  if (!res.ok) {
    let message = `HTTP ${res.status}`;
    try {
      const body = (await res.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // keep default message
    }
    throw new ApiError(res.status, message);
  }
  return (await res.json()) as T;
}

export const api = {
  me: () => request<User>('/api/auth/me'),
  login: (username: string, password: string) =>
    request<User>('/api/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),
  logout: () => request<{ status: string }>('/api/auth/logout', { method: 'POST' }),
  listTopics: () => request<Topic[]>('/api/topics'),
  getTopic: (id: number) =>
    request<{ topic: Topic; steps: Step[] }>(`/api/topics/${id}`),
  reportProgress: (topicId: number, report: ProgressReport) =>
    request<Progress>(`/api/topics/${topicId}/progress`, {
      method: 'PATCH',
      body: JSON.stringify(report),
    }),
  fileUrl: (fileId: number) => `/api/files/${fileId}`,
};
