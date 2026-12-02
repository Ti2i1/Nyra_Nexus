export interface Health {
  protocolVersion: number;
  schemaVersion: number;
  execution: string;
}

export interface Project {
  id: string;
  name: string;
  root: string;
  createdAt: string;
}

export interface CoreEvent {
  sequence: number;
  kind: string;
  projectId: string;
  time: string;
}

interface Desktop {
  Reconnect(): Promise<Health>;
  Projects(after: string): Promise<Project[]>;
  RegisterProject(name: string, root: string): Promise<Project>;
  Events(after: number): Promise<CoreEvent[]>;
}

declare global {
  interface Window {
    go?: { main: { Desktop: Desktop } };
  }
}

export function desktop(): Desktop {
  const bridge = window.go?.main.Desktop;
  if (!bridge) throw new Error('The local desktop bridge is unavailable.');
  return bridge;
}
