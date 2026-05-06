export type Safety = "always" | "timecost" | "decision";

export interface Match {
  path: string;
  bytes: number;
}

export interface Category {
  id: string;
  name: string;
  description: string;
  group: string;
  safety: Safety;
  default: boolean;
  bytes: number;
  items: number;
  matches: Match[];
}

export interface DiskInfo {
  totalBytes: number;
  usedBytes: number;
  freeBytes: number;
}

export interface ScanResult {
  disk: DiskInfo;
  categories: Category[];
  scannedAt: string;
}

export interface CleanEvent {
  type: "start" | "category" | "item" | "done" | "error" | "log";
  categoryId?: string;
  path?: string;
  bytes?: number;
  bytesFreed?: number;
  message?: string;
  dryRun?: boolean;
}

export interface HistoryEntry {
  when: string;
  ids: string[];
  bytesFreed: number;
  dryRun: boolean;
}
