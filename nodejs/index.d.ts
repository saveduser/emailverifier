
export interface VerificationResult {
  email: string;
  isSyntaxValid: boolean;
  domainExists: boolean;
  hasMXRecords: boolean;
  hasAddressRecords?: boolean;
  isValid: boolean;
  status: string;
  error?: string;
  isDisposable?: boolean;
}

export function verifyEmail(email: string): number;
export function verifyEmailsBatch(emails: string[]): boolean[];
export function verifyEmailsBatchDetailed(emails: string[]): VerificationResult[];
