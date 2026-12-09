export type PricingStatus = 'draft' | 'published' | 'retired';
export type AgreementStatus = 'active' | 'ended' | 'cancelled' | 'not_selected';

export interface BusServicePricing {
  id: string;
  plan_code: string;
  plan_name: string;
  description?: string;
  price_per_trip: number;
  status: PricingStatus;
  created_by_admin_id: string;
  created_by_admin_name?: string;
  active_owners_count: number;
  created_at: string;
  updated_at: string;
}

export interface CreateServicePricingPayload {
  plan_code: string;
  plan_name: string;
  description?: string;
  price_per_trip: number;
  publish_immediately: boolean;
}

export interface UpdateServicePricingPayload {
  plan_code: string;
  plan_name: string;
  description?: string;
  price_per_trip: number;
}

export interface BusOwnerPricingAgreement {
  agreement_id?: string;
  bus_owner_id: string;
  user_id?: string;
  company_name: string;
  contact_person: string;
  business_email: string;
  business_phone: string;
  license_number: string;
  verification_status: string;
  total_buses: number;
  pricing_id?: string;
  plan_code?: string;
  plan_name?: string;
  price_per_trip?: number;
  pricing_status?: PricingStatus;
  agreement_status: AgreementStatus;
  accepted_at?: string;
  effective_from?: string;
  ended_at?: string;
}
