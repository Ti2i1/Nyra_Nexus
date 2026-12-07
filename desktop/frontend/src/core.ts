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

export interface Provider {
  id: string;
  name: string;
  endpoint: string;
  model: string;
  enabled: boolean;
 thinking: string; reportUsage:boolean; timeoutSeconds:number;
}

export interface ProviderCheck {
  models: string[];
  durationMs: number;
}

export interface ChatMessage { role: 'user' | 'assistant'; content: string; }
export interface InferenceMetrics {finishReason:string;visibleBytes:number;reasoningBytes:number;hasFirstDelta:boolean;firstDeltaMs:number;usageReported:boolean;promptTokens:number;completionTokens:number;totalTokens:number;}
export interface ChatState { id: string; status: 'running' | 'completed' | 'failed' | 'cancelled'; content: string; error: string; durationMs: number; metrics?:InferenceMetrics; }

export interface CredentialStatus {configured:boolean;remembered:boolean;supported:boolean;}
export interface DebugEntry {sequence:number;taskId?:number;runId?:string;requestId?:string;at:string;scope:string;kind:string;detail:string;}
export interface ProviderStatus {id:string;state:string;checkedAt:string;latencyMs:number;detail:string;active:number;lastInference:string;inferenceAt:string;lastCallMs:number;calls:number;successes:number;errors:number;}
export interface SourceEntry {path:string;bytes:number;}
export interface SourceCatalog {files:SourceEntry[];limited:boolean;}
interface Desktop {
  ProviderStatuses(ids:string[]):Promise<ProviderStatus[]>;
  SourceCatalog(id:string):Promise<SourceCatalog>;
  CredentialStatus(id:string):Promise<CredentialStatus>;
  ConfigureCredential(id:string,key:string,remember:boolean):Promise<void>;
  FolderProject(name:string,root:string,create:boolean):Promise<Project>;
  DebugEntries():Promise<DebugEntry[]>;
  ExportDebug():Promise<string>;
  ChooseProjectFolder():Promise<string>;
  RunHistory():Promise<RunSummary[]>;
  GetTeamRun(id:string):Promise<TeamRun>;
  GetProposal(id:string):Promise<Proposal>;
  ExportProposal(id:string):Promise<string>;
  SystemSample():Promise<SystemSample>;
  CreateProject(name:string,root:string): Promise<Project>;
  Teams():Promise<TeamSummary[]>;
  GetTeam(id:string):Promise<TeamSpec>;
  SaveTeam(p:TeamSpec):Promise<TeamSpec>;
  RemoveTeam(id:string):Promise<void>;
  StartTeam(p:TeamRunParams):Promise<TeamRun>;
  TeamStatus():Promise<TeamRun>;
  CancelTeam():Promise<void>;
  ResumeInfo(id:string):Promise<ResumeInfo>;
  ResumeTeam(p:{id:string;approveEgress:boolean;approveCLI:boolean}):Promise<TeamRun>;
  Reconnect(): Promise<Health>;
  Projects(after: string): Promise<Project[]>;
  RegisterProject(name: string, root: string): Promise<Project>;
  Events(after: number): Promise<CoreEvent[]>;
  Providers(after: string): Promise<Provider[]>;
  SaveProvider(item: Provider): Promise<Provider>;
  RemoveProvider(id: string): Promise<void>;
  CheckProvider(endpoint: string): Promise<ProviderCheck>;
  SetProviderCredential(id: string, key: string): Promise<void>;
  DiscoverProvider(params: { endpoint: string; key: string; id: string }): Promise<ProviderCheck>;
  StartChat(params: {providerId: string; messages: ChatMessage[]; maxTokens: number}): Promise<ChatState>;
  ChatStatus(id: string): Promise<ChatState>;
  CancelChat(id: string): Promise<void>;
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

export interface AgentSpec { name: string; providerId: string; role: string; prompt: string; }
export interface TeamSpec { id: string; name: string; agents: AgentSpec[]; maxTokens: number; rounds: number; retries: number; toolCalls:number; continueOnWorkerFailure?:boolean; adaptive:boolean;parallelism:number;localSlots:number;continuous:boolean;cycleLimit:number;requireEvidence:boolean; leadCount?:number;stageEdits?:boolean;taskMode?:boolean;taskLimit?:number; messageLimit?:number; rosterLimit?:number; }
export interface TeamRunParams {teamId:string; projectId:string; goal:string; context:string; approveEgress:boolean;approveCLI:boolean;approveContinuous:boolean;approvedFiles:string[];workspace?:boolean;sandboxImage?:string;sandboxNetwork?:boolean;}
export interface AgentView { name:string; provider:string;providerId?:string; model:string; role:string; status:string; output:string; error:string; calls:number; durationMs:number; metrics?:InferenceMetrics;isLead?:boolean;readActions?:number;editActions?:number; }
export interface TeamEvent {sequence:number; at:string; from:number; to:number; kind:string; text:string;}
export interface TeamRun {taskMode?:boolean;taskLimit?:number;directMessages?:number;tasks?:TaskRecord[];resumedFrom?:string;resumeAvailable?:boolean;checkpointError?:boolean;id:string;teamName:string;projectId:string;goal:string;status:string;error:string;startedAt:string;finishedAt:string;agents:AgentView[];events:TeamEvent[];calls:number;maxCalls:number;maxTokens:number;report:string;reportedTokens?:number;usageCalls?:number;toolActions?:number;eventsDropped?:number;failedPhases?:number;activeCalls?:number;peakCalls?:number;parallelism?:number;localSlots?:number;adaptive?:boolean;continuous?:boolean;cycle?:number;cycleLimit?:number;cycleCalls?:number;cycleMaxCalls?:number;lastCycleStatus?:string;evidenceFiles?:number;completionTokens?:number;promptTokens?:number;measuredCallMs?:number;stageEdits?:boolean;stagedFiles?:number;readActions?:number;editActions?:number;staticPassed?:number;staticFailed?:number;staticSkipped?:number;autoContextReads?:number;candidatePath?:string;candidateError?:string;commandRuns?:number;commandSuccesses?:number;}

export interface GPUCounter {index:number;name:string;util:number;usedMiB:number;totalMiB:number;}
export interface SystemSample {gpus:GPUCounter[]|null;gpuAt:string;at:string;cpu:number|null;ramUsed:number;ramTotal:number;coreHeap:number;}

export interface RunSummary {id:string;teamName:string;projectId:string;goal:string;status:string;startedAt:string;}
export interface Proposal {summary:string;files:{path:string;content:string}[];}

export interface TeamSummary {id:string;name:string;}

export interface TaskRecord {id:number;agent:number;creator:number;kind:string;objective:string;acceptance:string;depends:number[]|null;status:string;result?:string;error?:string;reads:number;edits:number;checks:number;delegations:number;messagesSent?:number;supervision?:number;commands?:number;commandSuccesses?:number;calls:number;startedAt?:string;finishedAt?:string;}
export interface ResumeInfo {id:string;goal:string;destinations:string[];files:string[];remainingCalls:number;cli:boolean;sandboxImage?:string;sandboxNetwork?:boolean;}
