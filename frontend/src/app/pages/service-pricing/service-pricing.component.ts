import { Component, OnInit, OnDestroy, ChangeDetectorRef } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { RouterModule } from '@angular/router';
import { Subject, forkJoin, interval } from 'rxjs';
import { takeUntil } from 'rxjs/operators';
import { NavbarComponent } from '../../shared/components/navbar/navbar.component';
import { NotificationPanelComponent } from '../../shared/components/notification-panel/notification-panel.component';
import { NotificationService } from '../../core/services/notification.service';
import { AdminAuthService } from '../../core/services/admin-auth.service';
import { ServicePricingService } from '../../core/services/service-pricing.service';
import {
  AssistanceLevel,
  BusOwnerPricingAgreement,
  BusServicePricing,
  CreateServicePricingPayload,
  UpdateServicePricingPayload
} from '../../core/models/service-pricing.model';

@Component({
  selector: 'app-service-pricing',
  standalone: true,
  imports: [CommonModule, FormsModule, RouterModule, NavbarComponent, NotificationPanelComponent],
  templateUrl: './service-pricing.component.html',
  styleUrls: ['./service-pricing.component.scss']
})
export class ServicePricingComponent implements OnInit, OnDestroy {
  private destroy$ = new Subject<void>();

  // Header UI state
  showNotificationPanel = false;
  showProfileMenu = false;

  // Table 1: Options Catalog
  options: BusServicePricing[] = [];
  isLoadingOptions = false;
  optionSearch = '';
  optionStatusFilter = 'all';

  // Table 2: Bus Owners & Selected Options
  agreements: BusOwnerPricingAgreement[] = [];
  isLoadingAgreements = false;
  agreementSearch = '';
  agreementModeFilter = 'all_owners';
  agreementPricingFilter = '';
  lastSyncedAt: Date | null = null;

  // Feedback alerts
  feedbackAlert: { type: 'success' | 'error' | 'info'; message: string } | null = null;

  // Create / Edit Modal
  showOptionModal = false;
  isEditMode = false;
  editingOptionId: string | null = null;
  isSavingOption = false;
  formError = '';

  formPlanCode = '';
  formPlanName = '';
  formPricePerTrip: number | null = 0;
  formAssistanceLevel: AssistanceLevel = 'standard';
  formDescription = '';
  formPublishImmediately = true;
  formSelectedFeatures: string[] = [];
  customFeatureInput = '';

  readonly presetFeatures: string[] = [
    'Wheelchair Ramp Access',
    'Priority Boarding',
    'Trained Attendant',
    'Luggage & Escort Support',
    'Priority Reserved Seating',
    'Audio & Visual Announcements'
  ];

  constructor(
    private pricingService: ServicePricingService,
    public notificationService: NotificationService,
    private authService: AdminAuthService,
    private cdr: ChangeDetectorRef
  ) {}

  ngOnInit(): void {
    this.syncBothTables();

    // Lightweight background polling (every 15s) to catch Bus Owner App updates without refreshing
    interval(15000)
      .pipe(takeUntil(this.destroy$))
      .subscribe(() => {
        if (!this.showOptionModal) {
          this.loadAgreements(true);
        }
      });
  }

  ngOnDestroy(): void {
    this.destroy$.next();
    this.destroy$.complete();
  }

  toggleNotificationPanel(): void {
    this.showNotificationPanel = !this.showNotificationPanel;
  }

  closeNotificationPanel(): void {
    this.showNotificationPanel = false;
  }

  toggleProfileMenu(): void {
    this.showProfileMenu = !this.showProfileMenu;
  }

  logout(): void {
    this.authService.performLogout();
  }

  syncBothTables(): void {
    this.isLoadingOptions = true;
    this.isLoadingAgreements = true;

    forkJoin({
      optionsRes: this.pricingService.getOptions(this.optionStatusFilter, this.optionSearch),
      agreementsRes: this.pricingService.getAgreements(
        this.agreementSearch,
        this.agreementModeFilter,
        this.agreementPricingFilter
      )
    })
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: ({ optionsRes, agreementsRes }) => {
          this.options = optionsRes.options || [];
          this.agreements = agreementsRes.agreements || [];
          this.lastSyncedAt = new Date();
          this.isLoadingOptions = false;
          this.isLoadingAgreements = false;
          this.cdr.detectChanges();
        },
        error: (err) => {
          console.error('Error syncing pricing tables:', err);
          this.isLoadingOptions = false;
          this.isLoadingAgreements = false;
          this.showAlert('error', err?.error?.error || 'Failed to load service pricing data.');
          this.cdr.detectChanges();
        }
      });
  }

  loadOptions(): void {
    this.isLoadingOptions = true;
    this.pricingService
      .getOptions(this.optionStatusFilter, this.optionSearch)
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: (res) => {
          this.options = res.options || [];
          this.isLoadingOptions = false;
          this.cdr.detectChanges();
        },
        error: (err) => {
          console.error('Error loading options:', err);
          this.isLoadingOptions = false;
          this.cdr.detectChanges();
        }
      });
  }

  loadAgreements(silent: boolean = false): void {
    if (!silent) {
      this.isLoadingAgreements = true;
    }
    this.pricingService
      .getAgreements(this.agreementSearch, this.agreementModeFilter, this.agreementPricingFilter)
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: (res) => {
          this.agreements = res.agreements || [];
          this.lastSyncedAt = new Date();
          this.isLoadingAgreements = false;
          this.cdr.detectChanges();
        },
        error: (err) => {
          console.error('Error loading agreements:', err);
          this.isLoadingAgreements = false;
          this.cdr.detectChanges();
        }
      });
  }

  // Computed metrics
  get publishedCount(): number {
    return this.options.filter((o) => o.status === 'published').length;
  }

  get activeOwnersCount(): number {
    return this.agreements.filter((a) => a.agreement_status === 'active').length;
  }

  get unassignedOwnersCount(): number {
    return this.agreements.filter((a) => a.agreement_status === 'not_selected').length;
  }

  // Modal helpers
  openCreateModal(): void {
    this.isEditMode = false;
    this.editingOptionId = null;
    this.formError = '';
    this.formPlanCode = '';
    this.formPlanName = '';
    this.formPricePerTrip = 150;
    this.formAssistanceLevel = 'standard';
    this.formDescription = '';
    this.formPublishImmediately = true;
    this.formSelectedFeatures = ['Wheelchair Ramp Access', 'Priority Boarding'];
    this.customFeatureInput = '';
    this.showOptionModal = true;
  }

  openEditModal(option: BusServicePricing): void {
    this.isEditMode = true;
    this.editingOptionId = option.id;
    this.formError = '';
    this.formPlanCode = option.plan_code;
    this.formPlanName = option.plan_name;
    this.formPricePerTrip = option.price_per_trip;
    this.formAssistanceLevel = option.assistance_level || 'standard';
    this.formDescription = option.description || '';
    this.formSelectedFeatures = [...(option.assistance_features || [])];
    this.customFeatureInput = '';
    this.showOptionModal = true;
  }

  closeOptionModal(): void {
    this.showOptionModal = false;
    this.isSavingOption = false;
  }

  isFeatureSelected(feature: string): boolean {
    return this.formSelectedFeatures.includes(feature);
  }

  toggleFeature(feature: string): void {
    if (this.isFeatureSelected(feature)) {
      this.formSelectedFeatures = this.formSelectedFeatures.filter((f) => f !== feature);
    } else {
      this.formSelectedFeatures = [...this.formSelectedFeatures, feature];
    }
  }

  addCustomFeature(): void {
    const trimmed = this.customFeatureInput.trim();
    if (!trimmed) return;
    if (!this.formSelectedFeatures.includes(trimmed)) {
      this.formSelectedFeatures = [...this.formSelectedFeatures, trimmed];
    }
    this.customFeatureInput = '';
  }

  removeFeature(feature: string): void {
    this.formSelectedFeatures = this.formSelectedFeatures.filter((f) => f !== feature);
  }

  saveOption(): void {
    this.formError = '';
    const code = this.formPlanCode.trim();
    const name = this.formPlanName.trim();
    const price = Number(this.formPricePerTrip);

    if (!code || code.length > 50) {
      this.formError = 'Plan Code is required (max 50 characters).';
      return;
    }
    if (!name || name.length > 100) {
      this.formError = 'Option Name is required (max 100 characters).';
      return;
    }
    if (!Number.isFinite(price) || price < 0) {
      this.formError = 'Price per trip must be a valid non-negative LKR amount.';
      return;
    }

    this.isSavingOption = true;

    if (this.isEditMode && this.editingOptionId) {
      const payload: UpdateServicePricingPayload = {
        plan_code: code,
        plan_name: name,
        description: this.formDescription.trim() || undefined,
        price_per_trip: price,
        assistance_level: this.formAssistanceLevel,
        assistance_features: this.formSelectedFeatures
      };

      this.pricingService
        .updateOption(this.editingOptionId, payload)
        .pipe(takeUntil(this.destroy$))
        .subscribe({
          next: (res) => {
            this.isSavingOption = false;
            this.showOptionModal = false;
            // Zero-refresh propagation: immediately re-sync both tables on the same screen
            this.syncBothTables();
            this.showAlert('success', `Updated "${res.option.plan_name}" — all subscribed bus owners updated immediately.`);
          },
          error: (err) => {
            this.isSavingOption = false;
            this.formError = err?.error?.error || 'Failed to update pricing option.';
            this.cdr.detectChanges();
          }
        });
    } else {
      const payload: CreateServicePricingPayload = {
        plan_code: code,
        plan_name: name,
        description: this.formDescription.trim() || undefined,
        price_per_trip: price,
        assistance_level: this.formAssistanceLevel,
        assistance_features: this.formSelectedFeatures,
        publish_immediately: this.formPublishImmediately
      };

      this.pricingService
        .createOption(payload)
        .pipe(takeUntil(this.destroy$))
        .subscribe({
          next: (res) => {
            this.isSavingOption = false;
            this.showOptionModal = false;
            this.syncBothTables();
            this.showAlert('success', `Created option "${res.option.plan_name}" (${res.option.status}).`);
          },
          error: (err) => {
            this.isSavingOption = false;
            this.formError = err?.error?.error || 'Failed to create pricing option.';
            this.cdr.detectChanges();
          }
        });
    }
  }

  publishOption(option: BusServicePricing): void {
    this.pricingService
      .publishOption(option.id)
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: () => {
          this.syncBothTables();
          this.showAlert('success', `"${option.plan_name}" is now Published and selectable by bus owners.`);
        },
        error: (err) => {
          this.showAlert('error', err?.error?.error || 'Failed to publish option.');
        }
      });
  }

  deactivateOption(option: BusServicePricing): void {
    const confirmMsg =
      option.active_owners_count > 0
        ? `Deactivate "${option.plan_name}"? ${option.active_owners_count} bus owner(s) currently use it — existing agreements remain visible, and new selections will be blocked.`
        : `Deactivate "${option.plan_name}"? Bus owners will no longer see it as an active choice.`;

    if (!window.confirm(confirmMsg)) {
      return;
    }

    this.pricingService
      .deactivateOption(option.id)
      .pipe(takeUntil(this.destroy$))
      .subscribe({
        next: () => {
          this.syncBothTables();
          this.showAlert('info', `"${option.plan_name}" has been deactivated.`);
        },
        error: (err) => {
          this.showAlert('error', err?.error?.error || 'Failed to deactivate option.');
        }
      });
  }

  private showAlert(type: 'success' | 'error' | 'info', message: string): void {
    this.feedbackAlert = { type, message };
    this.cdr.detectChanges();
    setTimeout(() => {
      if (this.feedbackAlert?.message === message) {
        this.feedbackAlert = null;
        this.cdr.detectChanges();
      }
    }, 6000);
  }
}
