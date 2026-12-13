export type VerificationStatus =
  | 'valid'
  | 'invalid_syntax'
  | 'domain_not_found'
  | 'no_mx'
  | 'dns_failure'
  | 'timeout'
  | 'cancelled';

export interface VerificationOptions {
  /** Maximum concurrent domain lookups in batch verification (default: 20). */
  workers?: number;
  /** Deadline in milliseconds for a single DNS lookup attempt (default: 3000). */
  timeoutMs?: number;
  /** Retries after the first attempt; 0 disables retries (default: 3). */
  maxRetries?: number;
  /** Base exponential backoff delay in milliseconds (default: 100). */
  retryDelayMs?: number;
  /** Whole-batch timeout cap in milliseconds (default: 60000). */
  batchTimeoutMs?: number;
  /** Flag known disposable/temporary email domains in Result.isDisposable (default: false). */
  checkDisposable?: boolean;
  /** Additional disposable domains to check alongside the built-in list. */
  disposableDomains?: string[];
}

export interface VerificationResult {
  email: string;
  isSyntaxValid: boolean;
  domainExists: boolean;
  hasMXRecords: boolean;
  hasAddressRecords?: boolean;
  isValid: boolean;
  status: VerificationStatus;
  error?: string;
  isDisposable?: boolean;
}

export interface VerificationSummary {
  total: number;
  valid: number;
  invalid: number;
  /** dns_failure + timeout + cancelled: results we could not decide. */
  inconclusive: number;
  byStatus: Partial<Record<VerificationStatus, number>>;
}

export function verifyEmail(email: string): boolean;
export function verifyEmailCode(email: string): number;
export function verifyEmailAsync(email: string): Promise<boolean>;
export function verifyEmailCodeAsync(email: string): Promise<number>;
export function verifyEmailsBatch(emails: string[], options?: VerificationOptions): boolean[];
export function verifyEmailsBatchAsync(emails: string[], options?: VerificationOptions): Promise<boolean[]>;
export function verifyEmailsBatchDetailed(emails: string[], options?: VerificationOptions): VerificationResult[];
export function verifyEmailsBatchDetailedAsync(emails: string[], options?: VerificationOptions): Promise<VerificationResult[]>;
export function verifyEmailsBatchSummary(emails: string[], options?: VerificationOptions): VerificationSummary;
export function verifyEmailsBatchSummaryAsync(emails: string[], options?: VerificationOptions): Promise<VerificationSummary>;
export function summarizeVerification(results: VerificationResult[]): VerificationSummary;
export const INCONCLUSIVE_STATUSES: VerificationStatus[];
