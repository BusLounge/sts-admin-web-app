import { Injectable } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import {
  BusOwnerPricingAgreement,
  BusServicePricing,
  CreateServicePricingPayload,
  UpdateServicePricingPayload
} from '../models/service-pricing.model';

@Injectable({
  providedIn: 'root'
})
export class ServicePricingService {
  private readonly adminApiUrl = `${environment.apiUrl}/admin`;

  constructor(private http: HttpClient) {}

  getOptions(status: string = 'all', search: string = ''): Observable<{ options: BusServicePricing[] }> {
    let params = new HttpParams();
    if (status && status !== 'all') {
      params = params.set('status', status);
    }
    if (search.trim()) {
      params = params.set('search', search.trim());
    }
    params = params.set('_t', Date.now().toString());
    return this.http.get<{ options: BusServicePricing[] }>(`${this.adminApiUrl}/service-pricing`, { params });
  }

  createOption(payload: CreateServicePricingPayload): Observable<{ message: string; option: BusServicePricing }> {
    return this.http.post<{ message: string; option: BusServicePricing }>(`${this.adminApiUrl}/service-pricing`, payload);
  }

  updateOption(id: string, payload: UpdateServicePricingPayload): Observable<{ message: string; option: BusServicePricing }> {
    return this.http.put<{ message: string; option: BusServicePricing }>(`${this.adminApiUrl}/service-pricing/${id}`, payload);
  }

  publishOption(id: string): Observable<{ message: string; option: BusServicePricing }> {
    return this.http.post<{ message: string; option: BusServicePricing }>(`${this.adminApiUrl}/service-pricing/${id}/publish`, {});
  }

  deactivateOption(id: string): Observable<{ message: string; option: BusServicePricing }> {
    return this.http.post<{ message: string; option: BusServicePricing }>(`${this.adminApiUrl}/service-pricing/${id}/deactivate`, {});
  }

  getAgreements(
    search: string = '',
    mode: string = 'all_owners',
    pricingId: string = ''
  ): Observable<{ agreements: BusOwnerPricingAgreement[] }> {
    let params = new HttpParams();
    if (search.trim()) {
      params = params.set('search', search.trim());
    }
    if (mode) {
      params = params.set('mode', mode);
    }
    if (pricingId) {
      params = params.set('pricing_id', pricingId);
    }
    params = params.set('_t', Date.now().toString());
    return this.http.get<{ agreements: BusOwnerPricingAgreement[] }>(`${this.adminApiUrl}/pricing-agreements`, { params });
  }
}
