export interface ApiErrorDetail {
  code: string;
  message: string;
  fields?: Record<string, string>;
}

export interface ApiErrorResponse {
  error: ApiErrorDetail;
}

export interface PaginationMetadata {
  page: number;
  page_size: number;
  last_page: number;
  total: number;
}

export type Role = "director" | "sales" | "operations" | "field_crew";

export interface UserMe {
  id: string;
  org_id: string;
  email: string;
  role: Role;
  activated: boolean;
}

export interface AuthSessionResponse {
  token: string;
  user: UserMe;
}

export interface Site {
  id: string;
  org_id: string;
  name: string;
  code?: string;
  lat?: number;
  lng?: number;
  address?: string;
  version: number;
  created_at: string;
  updated_at: string;
}

export interface Face {
  id: string;
  site_id: string;
  code: string;
  facing?: string;
  width_m?: number;
  height_m?: number;
  illuminated?: boolean;
  digital_slots?: number;
  monthly_impressions?: number;
  impression_source?: string;
  impression_date?: string;
  version: number;
}

export interface Client {
  id: string;
  name: string;
  contact_name?: string;
  contact_email?: string;
  contact_phone?: string;
}

export type BookingStatus = "hold" | "confirmed" | "cancelled" | "expired";

export interface Booking {
  id: string;
  face_id: string;
  client_id: string;
  start_date: string; // YYYY-MM-DD in Africa/Nairobi
  end_date: string; // YYYY-MM-DD in Africa/Nairobi
  status: BookingStatus;
  slots_used?: number;
  expires_at?: string;
  version: number;
}

export interface ProposalLineInput {
  face_id: string;
  start_date: string;
  end_date: string;
  media_rental_kes: number;
  production_kes: number;
  other_charges_kes: number;
}

export interface Proposal {
  id: string;
  slug: string;
  title: string;
  client_id?: string;
  revoked_at?: string | null;
  lines: ProposalLineInput[];
  created_at: string;
}

export interface SharedProposalView {
  slug: string;
  title: string;
  revoked: boolean;
  lines: Array<{
    face_id: string;
    face_code: string;
    site_name: string;
    start_date: string;
    end_date: string;
    campaign_days: number;
    campaign_impressions?: number;
    media_cpm_kes?: number;
    gross_cpm_kes?: number;
    impression_source?: string;
    impression_date?: string;
    approved_proof_count_12m: number;
    media_rental_kes: number;
    production_kes: number;
    other_charges_kes: number;
  }>;
}

export type ProofStatus = "pending" | "approved" | "rejected";

export interface Proof {
  id: string;
  booking_id: string;
  face_id: string;
  status: ProofStatus;
  captured_at: string;
  uploaded_at: string;
  lat?: number;
  lng?: number;
  accuracy_m?: number;
  distance_from_site_m?: number;
  flagged_distance: boolean;
  review_note?: string;
}

export interface UploadURLResponse {
  upload_url: string;
  object_key: string;
  expires_at: string;
}

export interface InvoiceLine {
  face_id: string;
  face_code: string;
  active_days: number;
  had_booking: boolean;
  had_proof: boolean;
  counted: boolean;
  reason?: string;
}

export interface PaymentAttempt {
  id: string;
  org_id: string;
  invoice_id: string;
  idempotency_key: string;
  phone: string;
  amount_kes: number;
  status: "created" | "queued" | "success" | "failed" | "unknown";
  created_at: string;
  resolved_at?: string | null;
}

export interface AvailabilitySlot {
  date: string;
  available: boolean;
  slots_free?: number;
  booking_id?: string;
}
