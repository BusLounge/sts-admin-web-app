# STS Platform — Comprehensive Database Schema Documentation

> **Database Engine:** PostgreSQL (Supabase Managed) | **Schema:** `public` (with cross-schema link to `auth.users`)
> **Inventory Summary:** **119 Base Tables** · **5 Views** · **31 Custom Enums** · **219 Explicit Foreign Keys** · **66 Logical Foreign References** · **1725 Columns**

This document provides the complete, authoritative schema reference for the **Smart Transit System (STS)** ecosystem across the Admin Web Dashboard (`sts-admin-web-app`), Passenger App, Driver/Conductor Apps, Lounge Portal, Settlement Engine, and ETA Telemetry Pipeline.

---

## Table of Contents
1. [Section 1: Master Index of All Database Tables & Views](#section-1-master-index-of-all-database-tables--views)
2. [Section 2: Entity-Relationship (ER) Diagrams](#section-2-entity-relationship-er-diagrams)
3. [Section 3: Complete Table-to-Table Mapping (FK / FR)](#section-3-complete-table-to-table-mapping-fk--fr)
4. [Section 4: PostgreSQL Custom Enum Types](#section-4-postgresql-custom-enum-types)
5. [Section 5: Full Column-by-Column Table Layouts](#section-5-full-column-by-column-table-layouts)

---

## Section 1: Master Index of All Database Tables & Views

### 1.1 Base Tables (117 Tables)

| # | Table Name | Domain / Module | Primary Key | Cols | Explicit FKs | Logical FRs | Purpose |
| :---: | :--- | :--- | :--- | :---: | :---: | :---: | :--- |
| 1 | [`admin_refresh_tokens`](#table-admin_refresh_tokens) | 1. Users, Auth & Admin RBAC | `id` | 12 | 1 | 0 | Stores hashed JWT refresh tokens and device metadata for Admin Dashboard sessions. |
| 2 | [`admin_users`](#table-admin_users) | 1. Users, Auth & Admin RBAC | `id` | 13 | 2 | 0 | Stores Admin Dashboard accounts with hierarchical RBAC roles (super_admin, supervisor, admin), scopes, and JSON permissions. |
| 3 | [`audit_logs`](#table-audit_logs) | 1. Users, Auth & Admin RBAC | `id` | 9 | 1 | 1 | System-wide security and mutation audit trail keyed by user and target entity. |
| 4 | [`fcm_tokens`](#table-fcm_tokens) | 1. Users, Auth & Admin RBAC | `user_id` | 3 | 1 | 0 | Firebase Cloud Messaging device push tokens mapped to Supabase Auth user IDs. |
| 5 | [`otp_master`](#table-otp_master) | 1. Users, Auth & Admin RBAC | `id` | 5 | 0 | 0 | Admin OTP inspection/audit log synced with OTP generation for operator onboarding support. |
| 6 | [`otp_rate_limits`](#table-otp_rate_limits) | 1. Users, Auth & Admin RBAC | `id` | 4 | 0 | 0 | Rate-limiting timestamps per phone/identifier to prevent OTP spam. |
| 7 | [`otp_verifications`](#table-otp_verifications) | 1. Users, Auth & Admin RBAC | `id` | 12 | 0 | 0 | Active and historical SMS OTP verification codes, expiry times, and attempt counters. |
| 8 | [`refresh_tokens`](#table-refresh_tokens) | 1. Users, Auth & Admin RBAC | `id` | 12 | 1 | 0 | Stores hashed JWT refresh tokens and device bindings for mobile app user sessions. |
| 9 | [`user_saved_cards`](#table-user_saved_cards) | 1. Users, Auth & Admin RBAC | `id` | 12 | 0 | 1 | Tokenized customer payment cards saved via PayHere for faster future checkouts. |
| 10 | [`user_sessions`](#table-user_sessions) | 1. Users, Auth & Admin RBAC | `id` | 16 | 1 | 0 | Active mobile/web device sessions tracking FCM/OneSignal push IDs and last activity. |
| 11 | [`users`](#table-users) | 1. Users, Auth & Admin RBAC | `id` | 23 | 0 | 1 | Core shared identity table for all mobile/platform users (passengers, bus owners, drivers, conductors, lounge owners/staff). |
| 12 | [`approval_requests`](#table-approval_requests) | 2. Fleet, Operators & Staff | `id` | 14 | 0 | 2 | Generic workflow queue tracking pending/approved/rejected verification requests across entity types. |
| 13 | [`bus_fuel_logs`](#table-bus_fuel_logs) | 2. Fleet, Operators & Staff | `id` | 14 | 3 | 0 | Fuel refill receipts, odometer readings, and cost logs recorded for fleet buses. |
| 14 | [`bus_maintenance_logs`](#table-bus_maintenance_logs) | 2. Fleet, Operators & Staff | `id` | 15 | 3 | 0 | Maintenance, repair, and service history logs with costs and odometer records per bus. |
| 15 | [`bus_owner_notifications`](#table-bus_owner_notifications) | 2. Fleet, Operators & Staff | `id` | 9 | 1 | 0 | In-app notification inbox for bus owners (staff requests, approvals, alerts). |
| 16 | [`bus_owner_pricing_agreements`](#table-bus_owner_pricing_agreements) | 2. Fleet, Operators & Staff | `id` | 10 | 3 | 0 | Records which dynamic Special Assistance & pricing option each bus owner accepted. |
| 17 | [`bus_owners`](#table-bus_owners) | 2. Fleet, Operators & Staff | `id` | 21 | 1 | 0 | Bus operator/company profiles, licenses, verification documents, and PayHere bank account details. |
| 18 | [`bus_seat_layout_seats`](#table-bus_seat_layout_seats) | 2. Fleet, Operators & Staff | `id` | 9 | 1 | 0 | Individual seat coordinates (row, position, window/aisle flags) belonging to a seat layout template. |
| 19 | [`bus_seat_layout_templates`](#table-bus_seat_layout_templates) | 2. Fleet, Operators & Staff | `id` | 9 | 1 | 0 | Reusable bus seating layout templates created by admins. |
| 20 | [`bus_service_pricing`](#table-bus_service_pricing) | 2. Fleet, Operators & Staff | `id` | 12 | 1 | 0 | Admin-managed Special Assistance tiers & fixed LKR per-trip pricing options for bus owners. |
| 21 | [`bus_staff`](#table-bus_staff) | 2. Fleet, Operators & Staff | `id` | 22 | 2 | 0 | Driver and conductor profiles, driving licenses, experience, and verification states. |
| 22 | [`bus_staff_employment`](#table-bus_staff_employment) | 2. Fleet, Operators & Staff | `id` | 14 | 2 | 0 | Employment history linking drivers/conductors to bus owners with status, salary, and ratings. |
| 23 | [`buses`](#table-buses) | 2. Fleet, Operators & Staff | `id` | 18 | 3 | 0 | Registered fleet vehicles linked to a bus owner, route permit, and seat layout template. |
| 24 | [`staff_bank_details`](#table-staff_bank_details) | 2. Fleet, Operators & Staff | `id` | 13 | 2 | 0 | Verified bank account details for drivers and conductors receiving automated settlement payouts. |
| 25 | [`active_trips`](#table-active_trips) | 3. Routes, Schedules & Telemetry | `id` | 22 | 7 | 0 | Tracks live telemetry, GPS coordinates, current/next stop, speed, and passenger count of ongoing trips. |
| 26 | [`bus_owner_routes`](#table-bus_owner_routes) | 3. Routes, Schedules & Telemetry | `id` | 8 | 2 | 1 | Custom route definitions created by bus owners selecting stops along a master route and direction (UP/DOWN). |
| 27 | [`current_locations`](#table-current_locations) | 3. Routes, Schedules & Telemetry | `trip_id` | 12 | 1 | 1 | Real-time simulated or tracked route point coordinates for animated trip route progress. |
| 28 | [`eta_predictions`](#table-eta_predictions) | 3. Routes, Schedules & Telemetry | `id` | 14 | 3 | 0 | Real-time ETA calculation snapshots and actual arrival tracking for active trips to stops and lounges. |
| 29 | [`master_route_stops`](#table-master_route_stops) | 3. Routes, Schedules & Telemetry | `id` | 9 | 1 | 0 | Ordered bus stops with geo-coordinates and arrival time offsets along each master route. |
| 30 | [`master_routes`](#table-master_routes) | 3. Routes, Schedules & Telemetry | `id` | 11 | 0 | 0 | Master intercity/regional bus route registry with route numbers, origin/destination cities, and polylines. |
| 31 | [`route_permits`](#table-route_permits) | 3. Routes, Schedules & Telemetry | `id` | 21 | 2 | 0 | Government-issued route permits authorizing a bus owner's vehicle registration on a master route. |
| 32 | [`route_segments`](#table-route_segments) | 3. Routes, Schedules & Telemetry | `id` | 17 | 1 | 2 | Directed graph segments between consecutive stops/lounges used for ETA and speed telemetry. |
| 33 | [`scheduled_trips`](#table-scheduled_trips) | 3. Routes, Schedules & Telemetry | `id` | 18 | 6 | 0 | Concrete dated bus trip instances generated from trip schedules with assigned crew and bookability. |
| 34 | [`search_logs`](#table-search_logs) | 3. Routes, Schedules & Telemetry | `id` | 10 | 3 | 0 | Analytics log of passenger origin/destination searches and response times. |
| 35 | [`segment_aggregate_stats`](#table-segment_aggregate_stats) | 3. Routes, Schedules & Telemetry | `id` | 19 | 3 | 0 | Aggregated statistical travel times (median/p95/avg speed) per route segment by time/day. |
| 36 | [`segment_historical_performance`](#table-segment_historical_performance) | 3. Routes, Schedules & Telemetry | `id` | 22 | 5 | 0 | Per-trip observed traversal duration, variance, weather, and speed metrics for each segment. |
| 37 | [`segment_performance_facts`](#table-segment_performance_facts) | 3. Routes, Schedules & Telemetry | `id` | 10 | 2 | 0 | Normalized ML/analytics fact table joining segment runs to trip context dimensions. |
| 38 | [`trip_contexts`](#table-trip_contexts) | 3. Routes, Schedules & Telemetry | `id` | 15 | 5 | 0 | Environmental and operational dimension record (day, weekend, holiday, weather, load) per trip. |
| 39 | [`trip_schedules`](#table-trip_schedules) | 3. Routes, Schedules & Telemetry | `id` | 19 | 4 | 0 | Recurring timetable templates (daily/weekly/interval) defined by bus owners for departures and fares. |
| 40 | [`trip_seats`](#table-trip_seats) | 3. Routes, Schedules & Telemetry | `id` | 18 | 5 | 0 | Real-time seat inventory matrix per scheduled trip (available, held, booked, blocked). |
| 41 | [`booking_intent_legs`](#table-booking_intent_legs) | 4. Unified Bookings & Payments | `id` | 9 | 1 | 2 | Normalized itinerary legs (outbound/transit/return bus or lounge/transport legs) linked to a booking intent. |
| 42 | [`booking_intents`](#table-booking_intents) | 4. Unified Bookings & Payments | `id` | 15 | 1 | 0 | Temporary seat/capacity holds and multi-leg checkout intents prior to payment confirmation. |
| 43 | [`bookings`](#table-bookings) | 4. Unified Bookings & Payments | `id` | 36 | 2 | 1 | Unified master booking record encompassing bus, lounge, and combined itineraries with totals and payment status. |
| 44 | [`bus_booking_seats`](#table-bus_booking_seats) | 4. Unified Bookings & Payments | `id` | 14 | 1 | 2 | Individual seat assignments and passenger demographics linked to a bus booking. |
| 45 | [`bus_bookings`](#table-bus_bookings) | 4. Unified Bookings & Payments | `id` | 20 | 1 | 5 | Bus-leg booking details (trip, boarding/alighting stops, seat count, fare, check-in/boarding state). |
| 46 | [`lounge_booking_driver_assignments`](#table-lounge_booking_driver_assignments) | 4. Unified Bookings & Payments | `id` | 10 | 5 | 0 | Assigns a lounge transfer driver to pick up/drop off guests for a lounge booking. |
| 47 | [`lounge_booking_guests`](#table-lounge_booking_guests) | 4. Unified Bookings & Payments | `id` | 13 | 1 | 0 | Guest roster and check-in/check-out timestamps for each lounge booking. |
| 48 | [`lounge_booking_pre_orders`](#table-lounge_booking_pre_orders) | 4. Unified Bookings & Payments | `id` | 20 | 3 | 1 | Marketplace food/service items pre-ordered as part of a lounge booking. |
| 49 | [`lounge_bookings`](#table-lounge_bookings) | 4. Unified Bookings & Payments | `id` | 36 | 2 | 4 | Lounge-leg reservations (scheduled/actual arrival, guests, pricing tier, QR code, and staff check-in/out). |
| 50 | [`lounge_capacity_holds`](#table-lounge_capacity_holds) | 4. Unified Bookings & Payments | `id` | 10 | 2 | 0 | Temporary guest slot holds preventing overbooking during an active checkout intent. |
| 51 | [`manual_booking_seats`](#table-manual_booking_seats) | 4. Unified Bookings & Payments | `id` | 7 | 2 | 0 | Seat-level records for phone/agent/walk-in manual bus bookings. |
| 52 | [`manual_seat_bookings`](#table-manual_seat_bookings) | 4. Unified Bookings & Payments | `id` | 27 | 4 | 0 | Conductor/agent/walk-in offline/manual bus bookings created outside the passenger app. |
| 53 | [`payment_attempts`](#table-payment_attempts) | 4. Unified Bookings & Payments | `id` | 9 | 1 | 0 | Tracks individual payment gateway initiation/resolution attempts per booking intent. |
| 54 | [`payment_audits`](#table-payment_audits) | 4. Unified Bookings & Payments | `id` | 28 | 1 | 0 | Detailed raw request/response/webhook reconciliation audit trail for payment gateway events. |
| 55 | [`refunds`](#table-refunds) | 4. Unified Bookings & Payments | `id` | 14 | 2 | 2 | Refund requests, 4-tier penalty calculations (system_cost), settlement clawback links, and admin approvals. |
| 56 | [`transactions`](#table-transactions) | 4. Unified Bookings & Payments | `id` | 13 | 0 | 2 | Unified financial transaction log across bookings, lounge orders, transport services, and wallet top-ups. |
| 57 | [`transport_bookings`](#table-transport_bookings) | 4. Unified Bookings & Payments | `id` | 23 | 1 | 4 | Last-mile pickup/drop vehicle bookings associated with a lounge stay or master booking. |
| 58 | [`districts`](#table-districts) | 5. Lounges, Marketplace & Inventory | `id` | 2 | 0 | 0 | Master lookup list of Sri Lankan administrative districts. |
| 59 | [`lounge_drivers`](#table-lounge_drivers) | 5. Lounges, Marketplace & Inventory | `id` | 10 | 1 | 0 | Registered shuttle/tuk-tuk/car drivers attached to a lounge for last-mile guest transfers. |
| 60 | [`lounge_inventory_discounts`](#table-lounge_inventory_discounts) | 5. Lounges, Marketplace & Inventory | `id` | 11 | 2 | 0 | Product-level discount campaigns and percentage/fixed markdowns for lounge marketplace items. |
| 61 | [`lounge_inventory_items`](#table-lounge_inventory_items) | 5. Lounges, Marketplace & Inventory | `id` | 11 | 2 | 0 | Admin-managed master catalog of standard inventory items available for lounges. |
| 62 | [`lounge_inventory_low_stock_alerts`](#table-lounge_inventory_low_stock_alerts) | 5. Lounges, Marketplace & Inventory | `id` | 13 | 1 | 0 | Automated stock-threshold alert records for lounge marketplace products. |
| 63 | [`lounge_inventory_transactions`](#table-lounge_inventory_transactions) | 5. Lounges, Marketplace & Inventory | `id` | 12 | 4 | 1 | Inventory ledger tracking sales, stock-ins, and manual adjustments per lounge product. |
| 64 | [`lounge_marketplace_categories`](#table-lounge_marketplace_categories) | 5. Lounges, Marketplace & Inventory | `id` | 10 | 1 | 0 | Hierarchical categories (parent/child) for lounge marketplace products and services. |
| 65 | [`lounge_order_items`](#table-lounge_order_items) | 5. Lounges, Marketplace & Inventory | `id` | 19 | 2 | 1 | Line items, quantities, modifiers, and kitchen preparation statuses within a lounge order. |
| 66 | [`lounge_orders`](#table-lounge_orders) | 5. Lounges, Marketplace & Inventory | `id` | 36 | 7 | 0 | Walk-in, table-service, or takeaway F&B/service orders placed inside a lounge. |
| 67 | [`lounge_owner_districts`](#table-lounge_owner_districts) | 5. Lounges, Marketplace & Inventory | `id` | 5 | 2 | 0 | Junction table mapping lounge owners to districts where they operate. |
| 68 | [`lounge_owners`](#table-lounge_owners) | 5. Lounges, Marketplace & Inventory | `id` | 20 | 3 | 0 | Lounge operator/business profiles, NIC/license verification state, and onboarding steps. |
| 69 | [`lounge_product_reviews`](#table-lounge_product_reviews) | 5. Lounges, Marketplace & Inventory | `id` | 19 | 5 | 0 | Customer ratings, verified purchase reviews, and owner responses for lounge marketplace items. |
| 70 | [`lounge_products`](#table-lounge_products) | 5. Lounges, Marketplace & Inventory | `id` | 34 | 3 | 0 | Lounge-specific marketplace catalog (food, services, combos) with pricing, stock, and availability windows. |
| 71 | [`lounge_promotions`](#table-lounge_promotions) | 5. Lounges, Marketplace & Inventory | `id` | 22 | 1 | 2 | Promo codes and discount rules configured per lounge for bookings or products. |
| 72 | [`lounge_routes`](#table-lounge_routes) | 5. Lounges, Marketplace & Inventory | `id` | 7 | 4 | 0 | Maps lounges to positions along master routes (between stop_before and stop_after). |
| 73 | [`lounge_settings`](#table-lounge_settings) | 5. Lounges, Marketplace & Inventory | `id` | 5 | 0 | 0 | Global operational settings for lounges (e.g., transfer buffer minutes). |
| 74 | [`lounge_special_packages`](#table-lounge_special_packages) | 5. Lounges, Marketplace & Inventory | `id` | 24 | 1 | 0 | Curated bundled lounge packages (meals, transport, places) per lounge. |
| 75 | [`lounge_staff`](#table-lounge_staff) | 5. Lounges, Marketplace & Inventory | `id` | 14 | 2 | 0 | Staff accounts employed at specific lounges with approval and employment statuses. |
| 76 | [`lounge_stop_metrics`](#table-lounge_stop_metrics) | 5. Lounges, Marketplace & Inventory | `id` | 12 | 2 | 0 | Historical dwell-time analytics (peak/off-peak/avg) for buses stopping at lounges along routes. |
| 77 | [`lounge_transport_location_prices`](#table-lounge_transport_location_prices) | 5. Lounges, Marketplace & Inventory | `lounge_id, location_id` | 6 | 2 | 0 | Vehicle-type fares (three-wheeler, car, van) for pickup/drop locations served by a lounge. |
| 78 | [`lounge_transport_locations`](#table-lounge_transport_locations) | 5. Lounges, Marketplace & Inventory | `id` | 10 | 1 | 0 | Named last-mile pickup/drop-off geo-locations configured per lounge. |
| 79 | [`lounges`](#table-lounges) | 5. Lounges, Marketplace & Inventory | `id` | 28 | 4 | 0 | Core lounge facility profiles (location, pricing per 1h/2h/3h/until-bus, amenities, capacity, verification). |
| 80 | [`suggested_lounges`](#table-suggested_lounges) | 5. Lounges, Marketplace & Inventory | `id` | 5 | 3 | 0 | Stores pre-computed pre-trip and post-trip lounge recommendations for legacy bookings. |
| 81 | [`company_wallet`](#table-company_wallet) | 6. Settlements, Wallets & Loyalty | `id` | 7 | 0 | 1 | Singleton company treasury wallet holding platform commissions and the reserve threshold for payouts. |
| 82 | [`lounge_owner_bank_details`](#table-lounge_owner_bank_details) | 6. Settlements, Wallets & Loyalty | `id` | 13 | 0 | 0 | Encrypted bank account details (AES IV + ciphertext) for lounge owners. |
| 83 | [`lounge_owner_bank_links`](#table-lounge_owner_bank_links) | 6. Settlements, Wallets & Loyalty | `id` | 5 | 3 | 0 | Associates a lounge owner and optional specific lounge to an encrypted bank detail record. |
| 84 | [`lounge_owner_wallet_transactions`](#table-lounge_owner_wallet_transactions) | 6. Settlements, Wallets & Loyalty | `id` | 14 | 1 | 3 | Credit/debit transaction ledger for lounge owner wallets (settlements and withdrawals). |
| 85 | [`lounge_owner_wallets`](#table-lounge_owner_wallets) | 6. Settlements, Wallets & Loyalty | `id` | 5 | 1 | 0 | Wallet balances maintained for lounge owners. |
| 86 | [`passenger_loyalty_ledger`](#table-passenger_loyalty_ledger) | 6. Settlements, Wallets & Loyalty | `id` | 5 | 0 | 2 | Audit ledger awarding loyalty points per confirmed passenger booking. |
| 87 | [`payout_frequency_requests`](#table-payout_frequency_requests) | 6. Settlements, Wallets & Loyalty | `id` | 11 | 2 | 0 | Operator requests to switch payout cycle (e.g., 14-day to 7-day) with admin review status. |
| 88 | [`payout_tracker`](#table-payout_tracker) | 6. Settlements, Wallets & Loyalty | `id` | 12 | 1 | 0 | Tracks each payee's active payout cycle frequency (7/14 days), last payout date, and accumulated days. |
| 89 | [`settlement_batches`](#table-settlement_batches) | 6. Settlements, Wallets & Loyalty | `id` | 14 | 1 | 1 | Groups settled daily earnings for a payee into a completed or failed PayHere payout batch. |
| 90 | [`settlement_config`](#table-settlement_config) | 6. Settlements, Wallets & Loyalty | `id` | 6 | 0 | 0 | Dynamic key-value rules for default fares and revenue split percentages (bus/driver/conductor/lounge/company). |
| 91 | [`settlements`](#table-settlements) | 6. Settlements, Wallets & Loyalty | `id` | 21 | 2 | 3 | Per-booking/trip earning ledger rows (gross, commission, net) and refund clawbacks (is_deduction) per payee. |
| 92 | [`wallet_transactions`](#table-wallet_transactions) | 6. Settlements, Wallets & Loyalty | `id` | 13 | 0 | 2 | Immutable double-entry-style credit/debit ledger for company_wallet and user wallets including PayHere payout IDs. |
| 93 | [`wallets_passenger`](#table-wallets_passenger) | 6. Settlements, Wallets & Loyalty | `id` | 6 | 0 | 1 | Digital e-wallet balances for passenger users. |
| 94 | [`call_logs`](#table-call_logs) | 7. Passengers, Support & Road Reports | `id` | 12 | 0 | 3 | In-app VoIP/Agora call session logs between drivers, conductors, and passengers on trips. |
| 95 | [`complaint_escalation_history`](#table-complaint_escalation_history) | 7. Passengers, Support & Road Reports | `id` | 10 | 3 | 1 | Immutable audit log of complaint escalation level transitions and admin reassignments. |
| 96 | [`complaint_escalations`](#table-complaint_escalations) | 7. Passengers, Support & Road Reports | `complaint_id` | 10 | 3 | 0 | Current escalation state, assigned team, SLA due timestamp, and assigned admin per reported issue. |
| 97 | [`complaints`](#table-complaints) | 7. Passengers, Support & Road Reports | `id` | 12 | 0 | 1 | General user-submitted complaints table from mobile/web channels. |
| 98 | [`passengers`](#table-passengers) | 7. Passengers, Support & Road Reports | `id` | 24 | 2 | 0 | Passenger profiles, KYC/verification details, emergency contacts, total trips, and loyalty point balances. |
| 99 | [`rating_reviews_passenger`](#table-rating_reviews_passenger) | 7. Passengers, Support & Road Reports | `id` | 12 | 1 | 2 | Post-trip passenger ratings and quick tags for both bus journeys and lounge experiences. |
| 100 | [`report_issues`](#table-report_issues) | 7. Passengers, Support & Road Reports | `id` | 18 | 4 | 0 | Driver/conductor/passenger incident and complaint reports linked to trips and escalation workflows. |
| 101 | [`road_report_votes`](#table-road_report_votes) | 7. Passengers, Support & Road Reports | `id` | 5 | 2 | 0 | Community upvote/downvote records on crowd-sourced road hazard reports. |
| 102 | [`road_reports`](#table-road_reports) | 7. Passengers, Support & Road Reports | `id` | 14 | 2 | 0 | Waze-style crowd-sourced road hazards (crashes, speed traps, construction) with auto-expiry. |
| 103 | [`advertisement_calculation`](#table-advertisement_calculation) | 8. Advertising & Lounge Broadcasts | `traffic_level` | 4 | 0 | 0 | Lookup rates defining cost per playback second for each advertisement traffic level. |
| 104 | [`advertisement_cost_aggregates`](#table-advertisement_cost_aggregates) | 8. Advertising & Lounge Broadcasts | `advertisement_id, traffic_level, cost_date` | 8 | 1 | 1 | Daily aggregated play counts, playback seconds, and billed costs per advertisement and traffic tier. |
| 105 | [`advertisement_groups`](#table-advertisement_groups) | 8. Advertising & Lounge Broadcasts | `id` | 6 | 0 | 0 | Logical playlists/groups mapping advertisements to target lounges. |
| 106 | [`advertisement_playback_logs`](#table-advertisement_playback_logs) | 8. Advertising & Lounge Broadcasts | `id` | 7 | 1 | 1 | Raw audit log of individual advertisement playback events on lounge TVs. |
| 107 | [`advertisements`](#table-advertisements) | 8. Advertising & Lounge Broadcasts | `id` | 29 | 0 | 0 | Master campaign definitions, media URLs, targeting, priority, and recurrence schedules for lounge digital signage. |
| 108 | [`broadcast_messages`](#table-broadcast_messages) | 8. Advertising & Lounge Broadcasts | `id` | 11 | 0 | 0 | Emergency/promotional text ticker announcements displayed on lounge TV screens. |
| 109 | [`lounge_ads`](#table-lounge_ads) | 8. Advertising & Lounge Broadcasts | `id` | 11 | 1 | 0 | Lounge-specific or global fallback TV advertisement media assets. |
| 110 | [`admin_notification_settings`](#table-admin_notification_settings) | 9. Settings, Localization & Legacy | `id` | 8 | 0 | 0 | Stores admin SMS/mobile notification recipient arrays grouped by entity verification request type. |
| 111 | [`booking_intents_legacy`](#table-booking_intents_legacy) | 9. Settings, Localization & Legacy | `id` | 42 | 4 | 4 | Archived V1 booking intent table with flat outbound/return JSON payloads. |
| 112 | [`bookings_legacy`](#table-bookings_legacy) | 9. Settings, Localization & Legacy | `id` | 42 | 2 | 0 | Archived V1 master bookings table. |
| 113 | [`bus_booking_seats_legacy`](#table-bus_booking_seats_legacy) | 9. Settings, Localization & Legacy | `id` | 14 | 3 | 0 | Archived V1 bus booking seat records. |
| 114 | [`bus_bookings_legacy`](#table-bus_bookings_legacy) | 9. Settings, Localization & Legacy | `id` | 24 | 6 | 0 | Archived V1 bus bookings table. |
| 115 | [`lounge_booking_driver_assignments_legacy`](#table-lounge_booking_driver_assignments_legacy) | 9. Settings, Localization & Legacy | `*(None)*` | 10 | 0 | 3 | Archived V1 driver assignment table. |
| 116 | [`lounge_bookings_legacy`](#table-lounge_bookings_legacy) | 9. Settings, Localization & Legacy | `id` | 45 | 6 | 1 | Archived V1 lounge bookings table. |
| 117 | [`system_settings`](#table-system_settings) | 9. Settings, Localization & Legacy | `id` | 6 | 0 | 0 | Global JSON/text configuration key-value pairs (e.g., admin notification preferences). |
| 118 | [`translations`](#table-translations) | 9. Settings, Localization & Legacy | `id` | 5 | 0 | 0 | Multi-language dictionary mapping text keys to English, Sinhala, and Tamil translations. |
| 119 | [`transport_bookings_legacy`](#table-transport_bookings_legacy) | 9. Settings, Localization & Legacy | `id` | 19 | 4 | 0 | Archived V1 transport bookings table. |

### 1.2 Database Views (5 Views)

| # | View Name | Cols | Purpose |
| :---: | :--- | :---: | :--- |
| 1 | [`buses_with_total_seats`](#view-buses_with_total_seats) | 19 | Read-only view joining buses with their seat layout template to expose total_seats. |
| 2 | [`v_complete_users`](#view-v_complete_users) | 11 | Read-only view joining users with role-specific profile completeness details. |
| 3 | [`v_pending_profiles`](#view-v_pending_profiles) | 8 | Read-only view surfacing unverified or incomplete operator/staff/lounge owner profiles for admin review. |
| 4 | [`v_route_stop_pairs`](#view-v_route_stop_pairs) | 12 | Read-only view enumerating valid origin-destination stop pairs and distances along master routes. |
| 5 | [`v_unique_stops`](#view-v_unique_stops) | 6 | Read-only view of deduplicated stop names and coordinates across master_route_stops. |

---

## Section 2: Entity-Relationship (ER) Diagrams

Because the database spans 117 tables across 9 functional modules, the architecture is presented as a **Cross-Domain Core Hub** followed by **6 domain-focused ER diagrams**.

### 2.1 High-Level Cross-Domain Architecture Hub

```mermaid
erDiagram
    users ||--o| passengers : "passenger profile"
    users ||--o| bus_owners : "operator profile"
    users ||--o| bus_staff : "driver or conductor"
    users ||--o{ lounge_owners : "lounge owner"
    users ||--o{ booking_intents : "initiates checkout"
    users ||--o{ bookings : "owns booking"
    users ||--o{ settlements : "receives earnings"
    users ||--o{ report_issues : "reports issue"
    bus_owners ||--o{ route_permits : "holds"
    bus_owners ||--o{ buses : "owns fleet"
    master_routes ||--o{ master_route_stops : "has stops"
    master_routes ||--o{ route_permits : "permits on"
    scheduled_trips ||--o{ active_trips : "live execution"
    scheduled_trips ||--o{ bus_bookings : "serves"
    booking_intents ||--o{ booking_intent_legs : "splits legs"
    bookings ||--o{ bus_bookings : "bus leg"
    bookings ||--o{ lounge_bookings : "lounge leg"
    bookings ||--o{ settlements : "generates splits"
    bookings ||--o{ refunds : "refund requests"
    lounges ||--o{ lounge_bookings : "hosts guests"
    lounges ||--o{ lounge_products : "sells items"
    admin_users ||--o{ complaint_escalations : "assigned triage"
```

### 2.2 Identity, Admin RBAC & Fleet Operations

```mermaid
erDiagram
    admin_users ||--o{ admin_users : "supervises / created_by"
    admin_users ||--o{ admin_refresh_tokens : "issues"
    admin_users ||--o{ bus_seat_layout_templates : "creates"
    admin_users ||--o{ bus_service_pricing : "creates pricing option"
    bus_service_pricing ||--o{ bus_owner_pricing_agreements : "selected plan"
    bus_owners ||--o{ bus_owner_pricing_agreements : "active agreement"
    users ||--o{ bus_owner_pricing_agreements : "accepted by"
    users ||--o{ refresh_tokens : "issues mobile JWT"
    users ||--o{ user_sessions : "tracks device"
    users ||--o{ user_saved_cards : "saves PayHere token"
    users ||--o{ audit_logs : "audited actions"
    users ||--o| bus_owners : "1:1 operator"
    users ||--o| bus_staff : "1:1 staff"
    bus_owners ||--o{ buses : "owns"
    bus_owners ||--o{ bus_staff_employment : "employs"
    bus_staff ||--o{ bus_staff_employment : "employment record"
    bus_staff ||--o{ staff_bank_details : "payout bank info"
    bus_seat_layout_templates ||--o{ bus_seat_layout_seats : "defines seats"
    bus_seat_layout_templates ||--o{ buses : "assigned layout"
    buses ||--o{ bus_fuel_logs : "logs fuel"
    buses ||--o{ bus_maintenance_logs : "logs service"
    bus_owners ||--o{ bus_owner_notifications : "notifies"
    bus_owners ||--o{ bus_fuel_logs : "recorded by"
    bus_owners ||--o{ bus_maintenance_logs : "recorded by"
```

### 2.3 Routes, Schedules, Live Trips & Telemetry / ETA

```mermaid
erDiagram
    master_routes ||--o{ master_route_stops : "ordered stops"
    master_routes ||--o{ bus_owner_routes : "operator variant"
    master_routes ||--o{ route_permits : "authorized route"
    master_routes ||--o{ route_segments : "telemetry segments"
    bus_owners ||--o{ trip_schedules : "recurring timetable"
    bus_owner_routes ||--o{ trip_schedules : "route variant"
    buses ||--o{ trip_schedules : "default vehicle"
    trip_schedules ||--o{ scheduled_trips : "generates trips"
    route_permits ||--o{ scheduled_trips : "under permit"
    bus_staff ||--o{ scheduled_trips : "driver / conductor"
    scheduled_trips ||--o{ trip_seats : "seat inventory"
    scheduled_trips ||--o{ active_trips : "real-time tracking"
    buses ||--o{ active_trips : "executes"
    active_trips ||--o{ eta_predictions : "computes ETA"
    active_trips ||--o{ trip_contexts : "contextualizes"
    route_segments ||--o{ segment_aggregate_stats : "baseline stats"
    route_segments ||--o{ segment_historical_performance : "historical runs"
    trip_contexts ||--o{ segment_performance_facts : "analytics facts"
    route_segments ||--o{ segment_performance_facts : "segment metrics"
```

### 2.4 Unified Bookings, Intents, Seats, Transport & Refunds

```mermaid
erDiagram
    users ||--o{ booking_intents : "starts hold"
    booking_intents ||--o{ booking_intent_legs : "contains legs"
    booking_intents ||--o{ trip_seats : "holds seats"
    booking_intents ||--o{ lounge_capacity_holds : "holds capacity"
    booking_intents ||--o{ payment_attempts : "gateway attempts"
    booking_intents ||--o{ payment_audits : "webhook audits"
    booking_intents ||--o| bookings : "confirms into"
    bookings ||--o{ bus_bookings : "bus reservations"
    bookings ||--o{ lounge_bookings : "lounge reservations"
    bookings ||--o{ transport_bookings : "last-mile rides"
    bookings ||--o{ refunds : "refund claims"
    admin_users ||--o{ refunds : "approves / rejects"
    bus_bookings ||--o{ bus_booking_seats : "passenger seats"
    scheduled_trips ||--o{ bus_bookings : "booked on trip"
    scheduled_trips ||--o{ manual_seat_bookings : "walk-in / agent"
    manual_seat_bookings ||--o{ manual_booking_seats : "manual seats"
    lounge_bookings ||--o{ lounge_booking_guests : "guest list"
    lounge_bookings ||--o{ lounge_booking_pre_orders : "F&B pre-orders"
    lounge_bookings ||--o{ lounge_booking_driver_assignments : "pickup driver"
```

### 2.5 Lounges, Marketplace Orders & Inventory

```mermaid
erDiagram
    users ||--o{ lounge_owners : "owns account"
    districts ||--o{ lounge_owners : "district"
    lounge_owners ||--o{ lounge_owner_districts : "operates in"
    lounge_owners ||--o{ lounges : "manages"
    lounges ||--o{ lounge_staff : "employs"
    lounges ||--o{ lounge_drivers : "transfer drivers"
    lounges ||--o{ lounge_routes : "mapped to routes"
    lounges ||--o{ lounge_stop_metrics : "dwell analytics"
    lounges ||--o{ lounge_special_packages : "bundled offers"
    lounges ||--o{ lounge_transport_locations : "pickup zones"
    lounge_transport_locations ||--o{ lounge_transport_location_prices : "vehicle fares"
    lounge_marketplace_categories ||--o{ lounge_marketplace_categories : "parent category"
    lounge_marketplace_categories ||--o{ lounge_inventory_items : "master items"
    lounge_inventory_items ||--o{ lounge_products : "instantiated as"
    lounges ||--o{ lounge_products : "catalog"
    lounges ||--o{ lounge_promotions : "promo codes"
    lounges ||--o{ lounge_orders : "in-lounge orders"
    lounge_orders ||--o{ lounge_order_items : "line items"
    lounge_products ||--o{ lounge_order_items : "ordered product"
    lounge_products ||--o{ lounge_inventory_transactions : "stock ledger"
    lounge_products ||--o{ lounge_inventory_discounts : "markdowns"
    lounge_products ||--o{ lounge_inventory_low_stock_alerts : "low stock"
    lounge_products ||--o{ lounge_product_reviews : "reviews"
```

### 2.6 Settlements, Company Wallet, Payee Wallets & Loyalty

```mermaid
erDiagram
    users ||--o{ settlements : "payee earnings"
    bookings ||--o{ settlements : "booking revenue"
    scheduled_trips ||--o{ settlements : "bus trip ref"
    lounge_bookings ||--o{ settlements : "lounge ref"
    settlement_batches ||--o{ settlements : "groups paid rows"
    users ||--o{ settlement_batches : "receives payout"
    settlement_batches ||--o| wallet_transactions : "PayHere debit txn"
    company_wallet ||--o{ wallet_transactions : "commission credits & payouts"
    users ||--o{ payout_tracker : "7/14-day cycle"
    users ||--o{ payout_frequency_requests : "requests 7-day cycle"
    users ||--o| wallets_passenger : "e-wallet"
    users ||--o{ transactions : "payment txns"
    users ||--o{ passenger_loyalty_ledger : "loyalty points"
    lounge_owners ||--o| lounge_owner_wallets : "lounge wallet"
    lounge_owner_wallets ||--o{ lounge_owner_wallet_transactions : "owner ledger"
    lounge_owners ||--o{ lounge_owner_bank_links : "links bank"
    lounge_owner_bank_details ||--o{ lounge_owner_bank_links : "encrypted bank"
```

### 2.7 Support, Escalations, Crowd Road Reports & Advertising

```mermaid
erDiagram
    users ||--o{ report_issues : "reports issue"
    scheduled_trips ||--o{ report_issues : "trip issue"
    active_trips ||--o{ report_issues : "live trip issue"
    report_issues ||--o| complaint_escalations : "current SLA state"
    report_issues ||--o{ complaint_escalation_history : "escalation audit"
    admin_users ||--o{ complaint_escalations : "assigned admin"
    admin_users ||--o{ complaint_escalation_history : "from / to admin"
    users ||--o{ road_reports : "submits hazard"
    active_trips ||--o{ road_reports : "hazard on trip"
    road_reports ||--o{ road_report_votes : "up/down votes"
    users ||--o{ road_report_votes : "votes"
    advertisement_calculation ||--o{ advertisement_playback_logs : "rate per traffic"
    advertisement_calculation ||--o{ advertisement_cost_aggregates : "daily cost tier"
    advertisements ||--o{ advertisement_playback_logs : "played log"
    advertisements ||--o{ advertisement_cost_aggregates : "cost rollup"
    lounges ||--o{ lounge_ads : "lounge TV ads"
```

---

## Section 3: Complete Table-to-Table Mapping (FK / FR)

This section lists **every explicit PostgreSQL Foreign Key (`FK`)** enforced by database constraints as well as **every logical Foreign Reference (`FR`)** implemented in application SQL joins/columns without a database `FOREIGN KEY` constraint.

### 3.1 Explicit Foreign Keys (`FK`) — 216 Constraints

| # | Source Table | Source Column(s) | Kind | Target `table.column` | Nullable | On Delete / Constraint Name |
| :---: | :--- | :--- | :---: | :--- | :---: | :--- |
| 1 | `active_trips` | `bus_id` | **FK** | `buses.id` | NO | `active_trips_bus_id_fkey` (ON DELETE CASCADE) |
| 2 | `active_trips` | `conductor_id` | **FK** | `bus_staff.id` | YES | `active_trips_conductor_id_fkey` (ON DELETE SET NULL) |
| 3 | `active_trips` | `current_stop_id` | **FK** | `master_route_stops.id` | YES | `active_trips_current_stop_id_fkey` |
| 4 | `active_trips` | `driver_id` | **FK** | `bus_staff.id` | NO | `active_trips_driver_id_fkey` (ON DELETE RESTRICT) |
| 5 | `active_trips` | `next_stop_id` | **FK** | `master_route_stops.id` | YES | `active_trips_next_stop_id_fkey` |
| 6 | `active_trips` | `permit_id` | **FK** | `route_permits.id` | NO | `active_trips_permit_id_fkey` (ON DELETE CASCADE) |
| 7 | `active_trips` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | NO | `active_trips_scheduled_trip_id_fkey` (ON DELETE CASCADE) |
| 8 | `admin_refresh_tokens` | `admin_user_id` | **FK** | `admin_users.id` | NO | `admin_refresh_tokens_admin_user_id_fkey` (ON DELETE CASCADE) |
| 9 | `admin_users` | `created_by` | **FK** | `admin_users.id` | YES | `admin_users_created_by_fkey` |
| 10 | `admin_users` | `supervisor_id` | **FK** | `admin_users.id` | YES | `admin_users_supervisor_id_fkey` (ON DELETE SET NULL) |
| 11 | `advertisement_cost_aggregates` | `traffic_level` | **FK** | `advertisement_calculation.traffic_level` | NO | `fk_ad_cost_agg_traffic_level` |
| 12 | `advertisement_playback_logs` | `traffic_level` | **FK** | `advertisement_calculation.traffic_level` | NO | `fk_ad_calc_traffic_level` |
| 13 | `audit_logs` | `user_id` | **FK** | `users.id` | YES | `audit_logs_user_id_fkey` (ON DELETE SET NULL) |
| 14 | `booking_intent_legs` | `booking_intent_id` | **FK** | `booking_intents.id` | NO | `fk_booking_intent` (ON DELETE CASCADE) |
| 15 | `booking_intents` | `user_id` | **FK** | `users.id` | NO | `fk_booking_intents_new_user` |
| 16 | `booking_intents_legacy` | `return_bus_booking_id` | **FK** | `bus_bookings_legacy.id` | YES | `booking_intents_return_bus_booking_id_fkey` |
| 17 | `booking_intents_legacy` | `return_post_lounge_booking_id` | **FK** | `lounge_bookings_legacy.id` | YES | `booking_intents_return_post_lounge_booking_id_fkey` |
| 18 | `booking_intents_legacy` | `return_pre_lounge_booking_id` | **FK** | `lounge_bookings_legacy.id` | YES | `booking_intents_return_pre_lounge_booking_id_fkey` |
| 19 | `booking_intents_legacy` | `user_id` | **FK** | `users.id` | NO | `booking_intents_user_id_fkey` |
| 20 | `bookings` | `booking_intent_id` | **FK** | `booking_intents.id` | NO | `fk_bookings_intent` |
| 21 | `bookings` | `user_id` | **FK** | `users.id` | NO | `fk_bookings_user` |
| 22 | `bookings_legacy` | `cancelled_by_user_id` | **FK** | `users.id` | YES | `bookings_cancelled_by_fkey` |
| 23 | `bookings_legacy` | `user_id` | **FK** | `users.id` | NO | `bookings_user_fkey` |
| 24 | `bus_booking_seats` | `bus_booking_id` | **FK** | `bus_bookings.id` | NO | `fk_bbs_bus_booking` (ON DELETE CASCADE) |
| 25 | `bus_booking_seats_legacy` | `bus_booking_id` | **FK** | `bus_bookings_legacy.id` | NO | `bus_booking_seats_booking_fkey` (ON DELETE CASCADE) |
| 26 | `bus_booking_seats_legacy` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | NO | `bus_booking_seats_trip_fkey` |
| 27 | `bus_booking_seats_legacy` | `trip_seat_id` | **FK** | `trip_seats.id` | YES | `bus_booking_seats_trip_seat_fkey` |
| 28 | `bus_bookings` | `booking_id` | **FK** | `bookings.id` | NO | `fk_bus_bookings_booking` (ON DELETE CASCADE) |
| 29 | `bus_bookings_legacy` | `alighting_stop_id` | **FK** | `master_route_stops.id` | YES | `bus_bookings_alighting_fkey` (ON DELETE SET NULL) |
| 30 | `bus_bookings_legacy` | `boarded_by_user_id` | **FK** | `users.id` | YES | `bus_bookings_boarding_staff_fkey` |
| 31 | `bus_bookings_legacy` | `boarding_stop_id` | **FK** | `master_route_stops.id` | YES | `bus_bookings_boarding_fkey` (ON DELETE SET NULL) |
| 32 | `bus_bookings_legacy` | `booking_id` | **FK** | `bookings_legacy.id` | NO | `bus_bookings_booking_fkey` (ON DELETE CASCADE) |
| 33 | `bus_bookings_legacy` | `checked_in_by_user_id` | **FK** | `users.id` | YES | `bus_bookings_checkin_staff_fkey` |
| 34 | `bus_bookings_legacy` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | NO | `bus_bookings_trip_fkey` |
| 35 | `bus_fuel_logs` | `bus_id` | **FK** | `buses.id` | NO | `bus_fuel_logs_bus_id_fkey` (ON DELETE CASCADE) |
| 36 | `bus_fuel_logs` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `bus_fuel_logs_bus_owner_id_fkey` (ON DELETE CASCADE) |
| 37 | `bus_fuel_logs` | `staff_id` | **FK** | `bus_staff.id` | NO | `bus_fuel_logs_staff_id_fkey` (ON DELETE CASCADE) |
| 38 | `bus_maintenance_logs` | `bus_id` | **FK** | `buses.id` | NO | `bus_maintenance_logs_bus_id_fkey` (ON DELETE CASCADE) |
| 39 | `bus_maintenance_logs` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `bus_maintenance_logs_bus_owner_id_fkey` (ON DELETE CASCADE) |
| 40 | `bus_maintenance_logs` | `staff_id` | **FK** | `bus_staff.id` | NO | `bus_maintenance_logs_staff_id_fkey` (ON DELETE CASCADE) |
| 41 | `bus_owner_notifications` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `bus_owner_notifications_bus_owner_id_fkey` (ON DELETE CASCADE) |
| 42 | `bus_owner_pricing_agreements` | `accepted_by_user_id` | **FK** | `users.id` | YES | `bus_owner_pricing_agreements_accepted_by_user_id_fkey` (ON DELETE RESTRICT) |
| 43 | `bus_owner_pricing_agreements` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `bus_owner_pricing_agreements_bus_owner_id_fkey` (ON DELETE RESTRICT) |
| 44 | `bus_owner_pricing_agreements` | `pricing_id` | **FK** | `bus_service_pricing.id` | NO | `bus_owner_pricing_agreements_pricing_id_fkey` (ON DELETE RESTRICT) |
| 45 | `bus_owner_routes` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `fk_bus_owner_routes_bus_owner` (ON DELETE CASCADE) |
| 46 | `bus_owner_routes` | `master_route_id` | **FK** | `master_routes.id` | NO | `fk_bus_owner_routes_master_route` (ON DELETE CASCADE) |
| 47 | `bus_owners` | `user_id` | **FK** | `users.id` | YES | `bus_owners_user_id_fkey` (ON DELETE CASCADE) |
| 48 | `bus_seat_layout_seats` | `template_id` | **FK** | `bus_seat_layout_templates.id` | NO | `bus_seat_layout_seats_template_id_fkey` (ON DELETE CASCADE) |
| 49 | `bus_seat_layout_templates` | `created_by` | **FK** | `admin_users.id` | NO | `bus_seat_layout_templates_created_by_fkey` |
| 50 | `bus_service_pricing` | `created_by_admin_id` | **FK** | `admin_users.id` | NO | `bus_service_pricing_created_by_admin_id_fkey` (ON DELETE RESTRICT) |
| 51 | `bus_staff` | `user_id` | **FK** | `users.id` | NO | `bus_staff_user_id_fkey` (ON DELETE CASCADE) |
| 52 | `bus_staff` | `verified_by` | **FK** | `users.id` | YES | `bus_staff_verified_by_fkey` |
| 53 | `bus_staff_employment` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `bus_staff_employment_bus_owner_id_fkey` (ON DELETE RESTRICT) |
| 54 | `bus_staff_employment` | `staff_id` | **FK** | `bus_staff.id` | NO | `bus_staff_employment_staff_id_fkey` (ON DELETE CASCADE) |
| 55 | `buses` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `fk_bus_owner` (ON DELETE CASCADE) |
| 56 | `buses` | `permit_id` | **FK** | `route_permits.id` | NO | `fk_permit` (ON DELETE RESTRICT) |
| 57 | `buses` | `seat_layout_id` | **FK** | `bus_seat_layout_templates.id` | YES | `fk_buses_seat_layout` (ON DELETE SET NULL) |
| 58 | `complaint_escalation_history` | `complaint_id` | **FK** | `report_issues.id` | NO | `complaint_escalation_history_complaint_id_fkey` (ON DELETE CASCADE) |
| 59 | `complaint_escalation_history` | `from_admin_id` | **FK** | `admin_users.id` | YES | `complaint_escalation_history_from_admin_id_fkey` |
| 60 | `complaint_escalation_history` | `to_admin_id` | **FK** | `admin_users.id` | YES | `complaint_escalation_history_to_admin_id_fkey` |
| 61 | `complaint_escalations` | `assigned_to_admin_id` | **FK** | `admin_users.id` | YES | `complaint_escalations_assigned_to_admin_id_fkey` |
| 62 | `complaint_escalations` | `complaint_id` | **FK** | `report_issues.id` | NO | `complaint_escalations_complaint_id_fkey` (ON DELETE CASCADE) |
| 63 | `complaint_escalations` | `previous_assigned_admin_id` | **FK** | `admin_users.id` | YES | `complaint_escalations_previous_assigned_admin_id_fkey` |
| 64 | `current_locations` | `route_id` | **FK** | `master_routes.id` | NO | `current_locations_route_id_fkey` (ON DELETE CASCADE) |
| 65 | `eta_predictions` | `active_trip_id` | **FK** | `active_trips.id` | NO | `eta_predictions_active_trip_id_fkey` (ON DELETE CASCADE) |
| 66 | `eta_predictions` | `lounge_id` | **FK** | `lounges.id` | YES | `eta_predictions_lounge_id_fkey` (ON DELETE SET NULL) |
| 67 | `eta_predictions` | `stop_id` | **FK** | `master_route_stops.id` | YES | `eta_predictions_stop_id_fkey` (ON DELETE SET NULL) |
| 68 | `fcm_tokens` | `user_id` | **FK** | `auth.users.id` | NO | `fcm_tokens_user_id_fkey` (ON DELETE CASCADE) |
| 69 | `lounge_ads` | `lounge_id` | **FK** | `lounges.id` | YES | `lounge_ads_lounge_id_fkey` (ON DELETE CASCADE) |
| 70 | `lounge_booking_driver_assignments` | `driver_id` | **FK** | `lounge_drivers.id` | NO | `fk_driver` |
| 71 | `lounge_booking_driver_assignments` | `driver_id` | **FK** | `lounge_drivers.id` | NO | `lounge_booking_driver_assignments_driver_id_fkey` (ON DELETE CASCADE) |
| 72 | `lounge_booking_driver_assignments` | `lounge_booking_id` | **FK** | `lounge_bookings.id` | NO | `lounge_booking_driver_assignments_lounge_booking_id_fkey` (ON DELETE CASCADE) |
| 73 | `lounge_booking_driver_assignments` | `lounge_id` | **FK** | `lounges.id` | NO | `fk_lounge` |
| 74 | `lounge_booking_driver_assignments` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_booking_driver_assignments_lounge_id_fkey` (ON DELETE CASCADE) |
| 75 | `lounge_booking_guests` | `lounge_booking_id` | **FK** | `lounge_bookings.id` | NO | `lounge_booking_guests_booking_fkey` (ON DELETE CASCADE) |
| 76 | `lounge_booking_pre_orders` | `delivered_by_user_id` | **FK** | `users.id` | YES | `lounge_booking_pre_orders_delivered_by_fkey` |
| 77 | `lounge_booking_pre_orders` | `lounge_booking_id` | **FK** | `lounge_bookings.id` | NO | `lounge_booking_pre_orders_lounge_booking_id_fkey` (ON DELETE CASCADE) |
| 78 | `lounge_booking_pre_orders` | `prepared_by_user_id` | **FK** | `users.id` | YES | `lounge_booking_pre_orders_prepared_by_fkey` |
| 79 | `lounge_bookings` | `bus_booking_id` | **FK** | `bus_bookings.id` | YES | `fk_lb_bus_booking` (ON DELETE CASCADE) |
| 80 | `lounge_bookings` | `master_booking_id` | **FK** | `bookings.id` | YES | `fk_lb_master_booking` (ON DELETE CASCADE) |
| 81 | `lounge_bookings_legacy` | `bus_booking_id` | **FK** | `bus_bookings_legacy.id` | YES | `lounge_bookings_bus_fkey` (ON DELETE SET NULL) |
| 82 | `lounge_bookings_legacy` | `cancelled_by_user_id` | **FK** | `users.id` | YES | `lounge_bookings_cancelled_by_fkey` |
| 83 | `lounge_bookings_legacy` | `checked_in_by_user_id` | **FK** | `users.id` | YES | `lounge_bookings_checkin_staff_fkey` |
| 84 | `lounge_bookings_legacy` | `checked_out_by_user_id` | **FK** | `users.id` | YES | `lounge_bookings_checkout_staff_fkey` |
| 85 | `lounge_bookings_legacy` | `lounge_id` | **FK** | `lounges.id` | YES | `lounge_bookings_lounge_fkey` (ON DELETE RESTRICT) |
| 86 | `lounge_bookings_legacy` | `user_id` | **FK** | `users.id` | YES | `lounge_bookings_user_id_fkey` |
| 87 | `lounge_capacity_holds` | `intent_id` | **FK** | `booking_intents.id` | NO | `lounge_capacity_holds_intent_id_fkey` (ON DELETE CASCADE) |
| 88 | `lounge_capacity_holds` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_capacity_holds_lounge_id_fkey` (ON DELETE CASCADE) |
| 89 | `lounge_drivers` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_drivers_lounge_id_fkey` (ON DELETE CASCADE) |
| 90 | `lounge_inventory_discounts` | `created_by_user_id` | **FK** | `users.id` | YES | `lounge_inventory_discounts_user_fk` (ON DELETE SET NULL) |
| 91 | `lounge_inventory_discounts` | `lounge_product_id` | **FK** | `lounge_products.id` | NO | `lounge_inventory_discounts_product_fk` (ON DELETE RESTRICT) |
| 92 | `lounge_inventory_items` | `category_id` | **FK** | `lounge_marketplace_categories.id` | NO | `lounge_inventory_items_category_fk` (ON DELETE RESTRICT) |
| 93 | `lounge_inventory_items` | `created_by_admin_id` | **FK** | `admin_users.id` | YES | `lounge_inventory_items_admin_fk` (ON DELETE SET NULL) |
| 94 | `lounge_inventory_low_stock_alerts` | `lounge_product_id` | **FK** | `lounge_products.id` | NO | `lounge_inventory_low_stock_product_fk` (ON DELETE RESTRICT) |
| 95 | `lounge_inventory_transactions` | `created_by_user_id` | **FK** | `users.id` | YES | `lounge_inventory_transactions_user_fk` (ON DELETE SET NULL) |
| 96 | `lounge_inventory_transactions` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_inventory_transactions_lounge_fk` (ON DELETE RESTRICT) |
| 97 | `lounge_inventory_transactions` | `lounge_product_id` | **FK** | `lounge_products.id` | NO | `lounge_inventory_transactions_product_fk` (ON DELETE RESTRICT) |
| 98 | `lounge_inventory_transactions` | `order_item_id` | **FK** | `lounge_order_items.id` | YES | `lounge_inventory_transactions_order_item_fk` (ON DELETE RESTRICT) |
| 99 | `lounge_marketplace_categories` | `parent_category_id` | **FK** | `lounge_marketplace_categories.id` | YES | `lounge_marketplace_categories_parent_fkey` (ON DELETE SET NULL) |
| 100 | `lounge_order_items` | `order_id` | **FK** | `lounge_orders.id` | NO | `lounge_order_items_order_fkey` (ON DELETE CASCADE) |
| 101 | `lounge_order_items` | `prepared_by_user_id` | **FK** | `users.id` | YES | `lounge_order_items_prepared_by_fkey` |
| 102 | `lounge_orders` | `cancelled_by_user_id` | **FK** | `users.id` | YES | `lounge_orders_cancelled_by_fkey` |
| 103 | `lounge_orders` | `lounge_booking_id` | **FK** | `lounge_bookings.id` | YES | `lounge_orders_booking_fkey` (ON DELETE CASCADE) |
| 104 | `lounge_orders` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_orders_lounge_fkey` (ON DELETE RESTRICT) |
| 105 | `lounge_orders` | `promotion_id` | **FK** | `lounge_promotions.id` | YES | `lounge_orders_promotion_fkey` (ON DELETE SET NULL) |
| 106 | `lounge_orders` | `served_by_user_id` | **FK** | `users.id` | YES | `lounge_orders_served_by_fkey` |
| 107 | `lounge_orders` | `taken_by_user_id` | **FK** | `users.id` | YES | `lounge_orders_taken_by_fkey` |
| 108 | `lounge_orders` | `user_id` | **FK** | `users.id` | YES | `lounge_orders_user_fkey` (ON DELETE SET NULL) |
| 109 | `lounge_owner_bank_links` | `bank_details_id` | **FK** | `lounge_owner_bank_details.id` | NO | `lounge_owner_bank_links_bank_details_id_fkey` (ON DELETE CASCADE) |
| 110 | `lounge_owner_bank_links` | `lounge_id` | **FK** | `lounges.id` | YES | `lounge_owner_bank_links_lounge_id_fkey` |
| 111 | `lounge_owner_bank_links` | `owner_id` | **FK** | `lounge_owners.id` | NO | `lounge_owner_bank_links_owner_id_fkey` (ON UPDATE CASCADE ON DELETE CASCADE) |
| 112 | `lounge_owner_districts` | `district_id` | **FK** | `districts.id` | YES | `lounge_owner_districts_district_id_fkey` |
| 113 | `lounge_owner_districts` | `owner_id` | **FK** | `lounge_owners.id` | NO | `lounge_owner_districts_owner_id_fkey` |
| 114 | `lounge_owner_wallet_transactions` | `wallet_id` | **FK** | `lounge_owner_wallets.id` | NO | `lounge_owner_wallet_transactions_wallet_id_fkey` (ON DELETE CASCADE) |
| 115 | `lounge_owner_wallets` | `owner_id` | **FK** | `lounge_owners.id` | NO | `lounge_owner_wallets_owner_id_fkey` (ON DELETE CASCADE) |
| 116 | `lounge_owners` | `district_id` | **FK** | `districts.id` | YES | `lounge_owners_district_id_fkey` |
| 117 | `lounge_owners` | `user_id` | **FK** | `users.id` | NO | `lounge_owners_user_id_fkey` (ON DELETE CASCADE) |
| 118 | `lounge_owners` | `verified_by` | **FK** | `users.id` | YES | `lounge_owners_verified_by_fkey` |
| 119 | `lounge_product_reviews` | `order_id` | **FK** | `lounge_orders.id` | YES | `lounge_product_reviews_order_fkey` (ON DELETE SET NULL) |
| 120 | `lounge_product_reviews` | `order_item_id` | **FK** | `lounge_order_items.id` | YES | `lounge_product_reviews_order_item_fkey` (ON DELETE SET NULL) |
| 121 | `lounge_product_reviews` | `owner_response_by_user_id` | **FK** | `users.id` | YES | `lounge_product_reviews_owner_response_fkey` |
| 122 | `lounge_product_reviews` | `product_id` | **FK** | `lounge_products.id` | NO | `lounge_product_reviews_product_fkey` (ON DELETE CASCADE) |
| 123 | `lounge_product_reviews` | `user_id` | **FK** | `users.id` | NO | `lounge_product_reviews_user_fkey` (ON DELETE CASCADE) |
| 124 | `lounge_products` | `category_id` | **FK** | `lounge_marketplace_categories.id` | NO | `lounge_products_category_fkey` (ON DELETE RESTRICT) |
| 125 | `lounge_products` | `inventory_item_id` | **FK** | `lounge_inventory_items.id` | YES | `lounge_products_inventory_item_fk` (ON DELETE RESTRICT) |
| 126 | `lounge_products` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_products_lounge_fkey` (ON DELETE CASCADE) |
| 127 | `lounge_promotions` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_promotions_lounge_fkey` (ON DELETE CASCADE) |
| 128 | `lounge_routes` | `lounge_id` | **FK** | `lounges.id` | NO | `fk_lounge_routes_lounge` (ON DELETE CASCADE) |
| 129 | `lounge_routes` | `master_route_id` | **FK** | `master_routes.id` | NO | `fk_lounge_routes_master_route` (ON DELETE CASCADE) |
| 130 | `lounge_routes` | `stop_after_id` | **FK** | `master_route_stops.id` | NO | `fk_lounge_routes_stop_after` (ON DELETE CASCADE) |
| 131 | `lounge_routes` | `stop_before_id` | **FK** | `master_route_stops.id` | NO | `fk_lounge_routes_stop_before` (ON DELETE CASCADE) |
| 132 | `lounge_special_packages` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_special_packages_lounge_id_fkey` (ON DELETE CASCADE) |
| 133 | `lounge_staff` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_staff_lounge_id_fkey` (ON DELETE CASCADE) |
| 134 | `lounge_staff` | `user_id` | **FK** | `users.id` | YES | `lounge_staff_user_id_fkey` (ON DELETE SET NULL) |
| 135 | `lounge_stop_metrics` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_stop_metrics_lounge_id_fkey` (ON DELETE CASCADE) |
| 136 | `lounge_stop_metrics` | `master_route_id` | **FK** | `master_routes.id` | NO | `lounge_stop_metrics_master_route_id_fkey` (ON DELETE CASCADE) |
| 137 | `lounge_transport_location_prices` | `location_id` | **FK** | `lounge_transport_locations.id` | NO | `lounge_transport_prices_location_fkey` (ON DELETE CASCADE) |
| 138 | `lounge_transport_location_prices` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_transport_prices_lounge_fkey` (ON DELETE CASCADE) |
| 139 | `lounge_transport_locations` | `lounge_id` | **FK** | `lounges.id` | NO | `lounge_transport_locations_lounge_id_fkey` (ON DELETE CASCADE) |
| 140 | `lounges` | `district` | **FK** | `districts.id` | YES | `lounges_district_fkey` |
| 141 | `lounges` | `lounge_owner_id` | **FK** | `lounge_owners.id` | NO | `lounges_lounge_owner_id_fkey` (ON DELETE CASCADE) |
| 142 | `lounges` | `marketplace_category_id` | **FK** | `lounge_marketplace_categories.id` | YES | `lounges_marketplace_category_id_fkey` |
| 143 | `lounges` | `owner_id` | **FK** | `lounge_owners.id` | YES | `lounges_owner_id_fkey` |
| 144 | `manual_booking_seats` | `manual_booking_id` | **FK** | `manual_seat_bookings.id` | NO | `manual_booking_seats_booking_fkey` (ON DELETE CASCADE) |
| 145 | `manual_booking_seats` | `trip_seat_id` | **FK** | `trip_seats.id` | NO | `manual_booking_seats_trip_seat_fkey` |
| 146 | `manual_seat_bookings` | `alighting_stop_id` | **FK** | `master_route_stops.id` | NO | `manual_seat_bookings_alighting_fkey` |
| 147 | `manual_seat_bookings` | `boarding_stop_id` | **FK** | `master_route_stops.id` | NO | `manual_seat_bookings_boarding_fkey` |
| 148 | `manual_seat_bookings` | `created_by_user_id` | **FK** | `users.id` | NO | `manual_seat_bookings_creator_fkey` |
| 149 | `manual_seat_bookings` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | NO | `manual_seat_bookings_trip_fkey` |
| 150 | `master_route_stops` | `master_route_id` | **FK** | `master_routes.id` | NO | `master_route_stops_master_route_id_fkey` (ON DELETE CASCADE) |
| 151 | `passengers` | `user_id` | **FK** | `users.id` | NO | `passengers_user_id_fkey` (ON DELETE CASCADE) |
| 152 | `passengers` | `verified_by` | **FK** | `users.id` | YES | `passengers_verified_by_fkey` |
| 153 | `payment_attempts` | `booking_intent_id` | **FK** | `booking_intents.id` | NO | `fk_payment_attempts_intent` (ON DELETE CASCADE) |
| 154 | `payment_audits` | `intent_id` | **FK** | `booking_intents.id` | YES | `payment_audits_intent_id_fkey` (ON DELETE CASCADE) |
| 155 | `payout_frequency_requests` | `reviewed_by` | **FK** | `users.id` | YES | `payout_frequency_requests_reviewed_by_fkey` |
| 156 | `payout_frequency_requests` | `user_id` | **FK** | `users.id` | NO | `payout_frequency_requests_user_id_fkey` (ON DELETE CASCADE) |
| 157 | `payout_tracker` | `payee_user_id` | **FK** | `users.id` | NO | `payout_tracker_payee_fkey` |
| 158 | `rating_reviews_passenger` | `booking_id` | **FK** | `bookings_legacy.id` | NO | `rating_reviews_passenger_booking_id_fkey` (ON DELETE CASCADE) |
| 159 | `refresh_tokens` | `user_id` | **FK** | `users.id` | NO | `refresh_tokens_user_id_fkey` (ON DELETE CASCADE) |
| 160 | `refunds` | `booking_id` | **FK** | `bookings.id` | NO | `fk_refunds_booking` (ON DELETE CASCADE) |
| 161 | `refunds` | `processed_by_admin_id` | **FK** | `admin_users.id` | YES | `refunds_processed_by_admin_id_fkey` |
| 162 | `report_issues` | `active_trip_id` | **FK** | `active_trips.id` | YES | `report_issues_active_trip_id_fkey` (ON DELETE SET NULL) |
| 163 | `report_issues` | `reported_by_id` | **FK** | `users.id` | NO | `report_issues_reported_by_id_fkey` (ON DELETE CASCADE) |
| 164 | `report_issues` | `resolved_by_id` | **FK** | `users.id` | YES | `report_issues_resolved_by_id_fkey` (ON DELETE SET NULL) |
| 165 | `report_issues` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | YES | `report_issues_scheduled_trip_id_fkey` (ON DELETE SET NULL) |
| 166 | `road_report_votes` | `report_id` | **FK** | `road_reports.id` | NO | `road_report_votes_report_id_fkey` (ON DELETE CASCADE) |
| 167 | `road_report_votes` | `user_id` | **FK** | `users.id` | NO | `road_report_votes_user_id_fkey` (ON DELETE CASCADE) |
| 168 | `road_reports` | `active_trip_id` | **FK** | `active_trips.id` | YES | `road_reports_active_trip_id_fkey` (ON DELETE SET NULL) |
| 169 | `road_reports` | `reported_by` | **FK** | `users.id` | YES | `road_reports_reported_by_fkey` (ON DELETE CASCADE) |
| 170 | `route_permits` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `route_permits_bus_owner_id_fkey` (ON DELETE CASCADE) |
| 171 | `route_permits` | `master_route_id` | **FK** | `master_routes.id` | NO | `route_permits_master_route_id_fkey` (ON DELETE SET NULL) |
| 172 | `route_segments` | `master_route_id` | **FK** | `master_routes.id` | NO | `route_segments_master_route_id_fkey` (ON DELETE CASCADE) |
| 173 | `scheduled_trips` | `assigned_conductor_id` | **FK** | `bus_staff.id` | YES | `scheduled_trips_assigned_conductor_id_fkey` (ON DELETE SET NULL) |
| 174 | `scheduled_trips` | `assigned_driver_id` | **FK** | `bus_staff.id` | YES | `scheduled_trips_assigned_driver_id_fkey` (ON DELETE SET NULL) |
| 175 | `scheduled_trips` | `bus_owner_route_id` | **FK** | `bus_owner_routes.id` | YES | `fk_scheduled_trips_bus_owner_route` (ON DELETE SET NULL) |
| 176 | `scheduled_trips` | `permit_id` | **FK** | `route_permits.id` | YES | `scheduled_trips_permit_id_fkey` (ON DELETE CASCADE) |
| 177 | `scheduled_trips` | `seat_layout_id` | **FK** | `bus_seat_layout_templates.id` | YES | `fk_scheduled_trips_seat_layout` (ON DELETE SET NULL) |
| 178 | `scheduled_trips` | `trip_schedule_id` | **FK** | `trip_schedules.id` | YES | `scheduled_trips_trip_schedule_id_fkey` (ON DELETE CASCADE) |
| 179 | `search_logs` | `from_stop_id` | **FK** | `master_route_stops.id` | YES | `search_logs_from_stop_id_fkey` |
| 180 | `search_logs` | `to_stop_id` | **FK** | `master_route_stops.id` | YES | `search_logs_to_stop_id_fkey` |
| 181 | `search_logs` | `user_id` | **FK** | `users.id` | YES | `search_logs_user_id_fkey` |
| 182 | `segment_aggregate_stats` | `bus_id` | **FK** | `buses.id` | YES | `segment_aggregate_stats_bus_id_fkey` (ON DELETE SET NULL) |
| 183 | `segment_aggregate_stats` | `driver_id` | **FK** | `bus_staff.id` | YES | `segment_aggregate_stats_driver_id_fkey` (ON DELETE SET NULL) |
| 184 | `segment_aggregate_stats` | `route_segment_id` | **FK** | `route_segments.id` | NO | `segment_aggregate_stats_route_segment_id_fkey` (ON DELETE CASCADE) |
| 185 | `segment_historical_performance` | `active_trip_id` | **FK** | `active_trips.id` | YES | `segment_historical_performance_active_trip_id_fkey` (ON DELETE SET NULL) |
| 186 | `segment_historical_performance` | `bus_id` | **FK** | `buses.id` | YES | `segment_historical_performance_bus_id_fkey` (ON DELETE SET NULL) |
| 187 | `segment_historical_performance` | `driver_id` | **FK** | `bus_staff.id` | YES | `segment_historical_performance_driver_id_fkey` (ON DELETE SET NULL) |
| 188 | `segment_historical_performance` | `route_segment_id` | **FK** | `route_segments.id` | NO | `segment_historical_performance_route_segment_id_fkey` (ON DELETE CASCADE) |
| 189 | `segment_historical_performance` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | YES | `segment_historical_performance_scheduled_trip_id_fkey` (ON DELETE SET NULL) |
| 190 | `segment_performance_facts` | `route_segment_id` | **FK** | `route_segments.id` | NO | `segment_performance_facts_route_segment_id_fkey` (ON DELETE CASCADE) |
| 191 | `segment_performance_facts` | `trip_context_id` | **FK** | `trip_contexts.id` | YES | `segment_performance_facts_trip_context_id_fkey` (ON DELETE CASCADE) |
| 192 | `settlement_batches` | `payee_user_id` | **FK** | `users.id` | NO | `settlement_batches_payee_fkey` |
| 193 | `settlements` | `booking_id` | **FK** | `bookings.id` | YES | `settlements_booking_fkey` |
| 194 | `settlements` | `payee_user_id` | **FK** | `users.id` | NO | `settlements_payee_fkey` |
| 195 | `staff_bank_details` | `staff_id` | **FK** | `bus_staff.id` | YES | `staff_bank_details_staff_id_fkey` (ON DELETE CASCADE) |
| 196 | `staff_bank_details` | `user_id` | **FK** | `users.id` | NO | `staff_bank_details_user_id_fkey` (ON DELETE CASCADE) |
| 197 | `suggested_lounges` | `booking_id` | **FK** | `bookings_legacy.id` | NO | `suggested_lounges_booking_id_fkey` (ON DELETE CASCADE) |
| 198 | `suggested_lounges` | `lounge_1_id` | **FK** | `lounges.id` | NO | `suggested_lounges_lounge_1_id_fkey` |
| 199 | `suggested_lounges` | `lounge_2_id` | **FK** | `lounges.id` | NO | `suggested_lounges_lounge_2_id_fkey` |
| 200 | `transport_bookings` | `booking_id` | **FK** | `bookings.id` | YES | `fk_tb_booking` (ON DELETE CASCADE) |
| 201 | `transport_bookings_legacy` | `booking_id` | **FK** | `bookings_legacy.id` | YES | `transport_bookings_booking_id_fkey` (ON DELETE SET NULL) |
| 202 | `transport_bookings_legacy` | `lounge_id` | **FK** | `lounges.id` | YES | `transport_bookings_lounge_id_fkey` (ON DELETE SET NULL) |
| 203 | `transport_bookings_legacy` | `pickup_location_id` | **FK** | `lounge_transport_locations.id` | YES | `transport_bookings_pickup_location_id_fkey` (ON DELETE SET NULL) |
| 204 | `transport_bookings_legacy` | `user_id` | **FK** | `users.id` | NO | `transport_bookings_user_id_fkey` |
| 205 | `trip_contexts` | `active_trip_id` | **FK** | `active_trips.id` | NO | `trip_contexts_active_trip_id_fkey` (ON DELETE CASCADE) |
| 206 | `trip_contexts` | `bus_id` | **FK** | `buses.id` | NO | `trip_contexts_bus_id_fkey` (ON DELETE RESTRICT) |
| 207 | `trip_contexts` | `driver_id` | **FK** | `bus_staff.id` | NO | `trip_contexts_driver_id_fkey` (ON DELETE RESTRICT) |
| 208 | `trip_contexts` | `route_id` | **FK** | `master_routes.id` | NO | `trip_contexts_route_id_fkey` (ON DELETE RESTRICT) |
| 209 | `trip_contexts` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | YES | `trip_contexts_scheduled_trip_id_fkey` (ON DELETE SET NULL) |
| 210 | `trip_schedules` | `bus_id` | **FK** | `buses.id` | YES | `trip_schedules_bus_id_fkey` (ON DELETE SET NULL) |
| 211 | `trip_schedules` | `bus_owner_id` | **FK** | `bus_owners.id` | NO | `trip_schedules_bus_owner_id_fkey` (ON DELETE CASCADE) |
| 212 | `trip_schedules` | `bus_owner_route_id` | **FK** | `bus_owner_routes.id` | YES | `fk_trip_schedules_bus_owner_route` (ON DELETE SET NULL) |
| 213 | `trip_schedules` | `permit_id` | **FK** | `route_permits.id` | YES | `trip_schedules_permit_id_fkey` (ON DELETE SET NULL) |
| 214 | `trip_seats` | `blocked_by_user_id` | **FK** | `users.id` | YES | `trip_seats_blocked_by_fkey` |
| 215 | `trip_seats` | `bus_booking_seat_id` | **FK** | `bus_booking_seats.id` | YES | `trip_seats_bus_booking_seat_fkey` (ON DELETE SET NULL) |
| 216 | `trip_seats` | `held_by_intent_id` | **FK** | `booking_intents.id` | YES | `fk_trip_seats_held_by_intent` (ON DELETE SET NULL) |
| 217 | `trip_seats` | `manual_booking_id` | **FK** | `manual_seat_bookings.id` | YES | `trip_seats_manual_booking_fkey` (ON DELETE SET NULL) |
| 218 | `trip_seats` | `scheduled_trip_id` | **FK** | `scheduled_trips.id` | NO | `trip_seats_trip_fkey` (ON DELETE CASCADE) |
| 219 | `user_sessions` | `user_id` | **FK** | `users.id` | NO | `user_sessions_user_id_fkey` (ON DELETE CASCADE) |

### 3.2 Logical Foreign References (`FR`) — Unconstrained References

The following **66 columns** act as relational links across tables via UUID/text values or UUID arrays (`[]`) without an explicit PostgreSQL `FOREIGN KEY` constraint in `pg_constraint` (often due to V2 table migrations, cross-service writes, or polymorphic `reference_id`/`entity_id` columns).

| # | Source Table | Source Column | Kind | Target `table.column` | Nullable | Relationship Notes |
| :---: | :--- | :--- | :---: | :--- | :---: | :--- |
| 1 | `advertisement_cost_aggregates` | `advertisement_id` | **FR** | `advertisements.id` | NO | Stored as text; logical reference to advertisements campaign ID |
| 2 | `advertisement_playback_logs` | `advertisement_id` | **FR** | `advertisements.id` | NO | Stored as text; logical reference to advertisements campaign ID |
| 3 | `approval_requests` | `action_taken_by` | **FR** | `admin_users.id / users.id` | YES | Actor UUID who approved or rejected the request |
| 4 | `approval_requests` | `entity_id` | **FR** | `bus_owners.id / buses.id / bus_staff.id / lounge_owners.id / lounges.id` | NO | Polymorphic UUID keyed by approval_requests.entity_type |
| 5 | `audit_logs` | `entity_id` | **FR** | `users.id / bookings.id / buses.id / (polymorphic)` | YES | Polymorphic target UUID keyed by audit_logs.entity_type |
| 6 | `booking_intent_legs` | `bus_booking_id` | **FR** | `bus_bookings.id` | YES | Populated after payment confirmation for bus legs |
| 7 | `booking_intent_legs` | `lounge_booking_id` | **FR** | `lounge_bookings.id` | YES | Populated after payment confirmation for lounge legs |
| 8 | `booking_intents_legacy` | `bus_booking_id` | **FR** | `bus_bookings_legacy.id` | YES | Legacy outbound bus booking link |
| 9 | `booking_intents_legacy` | `post_lounge_booking_id` | **FR** | `lounge_bookings_legacy.id` | YES | Legacy post-trip lounge booking link |
| 10 | `booking_intents_legacy` | `pre_lounge_booking_id` | **FR** | `lounge_bookings_legacy.id` | YES | Legacy pre-trip lounge booking link |
| 11 | `booking_intents_legacy` | `transit_lounge_booking_id` | **FR** | `lounge_bookings_legacy.id` | YES | Legacy transit lounge booking link |
| 12 | `bookings` | `cancelled_by_user_id` | **FR** | `users.id` | YES | User who cancelled the unified booking |
| 13 | `bus_booking_seats` | `scheduled_trip_id` | **FR** | `scheduled_trips.id` | NO | Direct trip link for seat lookups (unconstrained in V2) |
| 14 | `bus_booking_seats` | `trip_seat_id` | **FR** | `trip_seats.id` | YES | Reserved seat slot in trip_seats (unconstrained in V2) |
| 15 | `bus_bookings` | `alighting_stop_id` | **FR** | `master_route_stops.id` | YES | Passenger alighting stop along the route |
| 16 | `bus_bookings` | `boarded_by_user_id` | **FR** | `users.id` | YES | Conductor/driver user who scanned/boarded passenger |
| 17 | `bus_bookings` | `boarding_stop_id` | **FR** | `master_route_stops.id` | YES | Passenger boarding stop along the route |
| 18 | `bus_bookings` | `checked_in_by_user_id` | **FR** | `users.id` | YES | Conductor/staff user who checked in passenger |
| 19 | `bus_bookings` | `scheduled_trip_id` | **FR** | `scheduled_trips.id` | NO | Trip being booked (unconstrained in V2) |
| 20 | `bus_owner_routes` | `selected_stop_ids` | **FR** | `master_route_stops.id[]` | NO | Ordered UUID array of master_route_stops IDs |
| 21 | `call_logs` | `caller_id` | **FR** | `users.id` | NO | User initiating the in-app call |
| 22 | `call_logs` | `receiver_id` | **FR** | `users.id` | NO | User receiving the in-app call |
| 23 | `call_logs` | `trip_id` | **FR** | `scheduled_trips.id / active_trips.id` | NO | Trip context for VoIP call |
| 24 | `company_wallet` | `user_id` | **FR** | `users.id` | NO | Unique ledger owner placeholder UUID on singleton company_wallet (cloned from wallets_passenger) |
| 25 | `complaint_escalation_history` | `escalated_by` | **FR** | `admin_users.id / 'auto'` | NO | Varchar holding admin UUID or literal 'auto' for SLA auto-escalation |
| 26 | `complaints` | `user_id` | **FR** | `users.id` | YES | Complainant user ID |
| 27 | `current_locations` | `trip_id` | **FR** | `active_trips.id / scheduled_trips.id` | NO | Primary key serving as logical trip reference |
| 28 | `lounge_booking_driver_assignments_legacy` | `driver_id` | **FR** | `lounge_drivers.id` | YES | Legacy lounge driver reference |
| 29 | `lounge_booking_driver_assignments_legacy` | `lounge_booking_id` | **FR** | `lounge_bookings_legacy.id` | YES | Legacy lounge booking reference |
| 30 | `lounge_booking_driver_assignments_legacy` | `lounge_id` | **FR** | `lounges.id` | YES | Legacy lounge reference |
| 31 | `lounge_booking_pre_orders` | `product_id` | **FR** | `lounge_products.id` | YES | Marketplace product ordered (nullable for custom items) |
| 32 | `lounge_bookings` | `checked_in_by_user_id` | **FR** | `users.id` | YES | Lounge staff user who checked guest in |
| 33 | `lounge_bookings` | `checked_out_by_user_id` | **FR** | `users.id` | YES | Lounge staff user who checked guest out |
| 34 | `lounge_bookings` | `lounge_id` | **FR** | `lounges.id` | YES | Target lounge facility (unconstrained in V2) |
| 35 | `lounge_bookings` | `user_id` | **FR** | `users.id` | YES | Passenger user who owns the lounge booking |
| 36 | `lounge_bookings_legacy` | `master_booking_id` | **FR** | `bookings_legacy.id` | YES | Legacy parent booking reference |
| 37 | `lounge_inventory_transactions` | `reference_id` | **FR** | `lounge_orders.id / lounge_order_items.id` | YES | Stored as varchar reference for stock movement source |
| 38 | `lounge_order_items` | `product_id` | **FR** | `lounge_products.id` | NO | Product ordered in line item |
| 39 | `lounge_owner_wallet_transactions` | `admin_id` | **FR** | `admin_users.id` | YES | Admin user who processed/approved withdrawal |
| 40 | `lounge_owner_wallet_transactions` | `bank_details_id` | **FR** | `lounge_owner_bank_details.id` | YES | Bank account used for withdrawal transaction |
| 41 | `lounge_owner_wallet_transactions` | `owner_id` | **FR** | `lounge_owners.id` | NO | Denormalized lounge owner ID alongside wallet_id FK |
| 42 | `lounge_promotions` | `applicable_category_ids` | **FR** | `lounge_marketplace_categories.id[]` | YES | UUID array of scoped marketplace categories |
| 43 | `lounge_promotions` | `applicable_product_ids` | **FR** | `lounge_products.id[]` | YES | UUID array of scoped marketplace products |
| 44 | `passenger_loyalty_ledger` | `booking_id` | **FR** | `bookings.id` | NO | Stored as varchar; unique per booking to ensure idempotency |
| 45 | `passenger_loyalty_ledger` | `user_id` | **FR** | `users.id` | NO | Passenger user receiving loyalty points |
| 46 | `rating_reviews_passenger` | `lounge_id` | **FR** | `lounges.id` | YES | Reviewed lounge facility when applicable |
| 47 | `rating_reviews_passenger` | `user_id` | **FR** | `users.id` | NO | Passenger author of the rating/review |
| 48 | `refunds` | `leg_id` | **FR** | `booking_intent_legs.id` | YES | Specific itinerary leg being refunded (optional partial refund) |
| 49 | `refunds` | `transaction_id` | **FR** | `transactions.id` | YES | Original payment transaction associated with the refund |
| 50 | `route_segments` | `end_point_id` | **FR** | `master_route_stops.id / lounges.id` | YES | Polymorphic end node keyed by end_point_type |
| 51 | `route_segments` | `start_point_id` | **FR** | `master_route_stops.id / lounges.id` | YES | Polymorphic start node keyed by start_point_type |
| 52 | `settlement_batches` | `wallet_transaction_id` | **FR** | `wallet_transactions.id` | YES | Debit ledger row created when PayHere batch payout completes |
| 53 | `settlements` | `lounge_booking_id` | **FR** | `lounge_bookings.id` | YES | Lounge booking associated with a lounge_owner settlement |
| 54 | `settlements` | `scheduled_trip_id` | **FR** | `scheduled_trips.id` | YES | Bus trip associated with a bus_owner/driver/conductor settlement |
| 55 | `settlements` | `settlement_batch_id` | **FR** | `settlement_batches.id` | YES | Batch ID assigned once grouped and paid |
| 56 | `transactions` | `reference_id` | **FR** | `bookings.id / lounge_orders.id / transport_bookings.id / wallets_passenger.id` | YES | Polymorphic entity UUID keyed by transactions.reference_type |
| 57 | `transactions` | `user_id` | **FR** | `users.id` | NO | User initiating the financial transaction |
| 58 | `transport_bookings` | `driver_id` | **FR** | `lounge_drivers.id` | YES | Assigned lounge transfer driver |
| 59 | `transport_bookings` | `lounge_id` | **FR** | `lounges.id` | YES | Origin/destination lounge for transport |
| 60 | `transport_bookings` | `pickup_location_id` | **FR** | `lounge_transport_locations.id` | YES | Selected pickup/drop-off location |
| 61 | `transport_bookings` | `user_id` | **FR** | `users.id` | NO | Passenger requesting last-mile lounge transport |
| 62 | `user_saved_cards` | `user_id` | **FR** | `users.id` | NO | User owning the saved gateway payment token |
| 63 | `users` | `wallet_id` | **FR** | `wallet_transactions.wallet_id` | NO | Unique payee/user wallet identifier referenced by wallet_transactions |
| 64 | `wallet_transactions` | `reference_id` | **FR** | `settlement_batches.id / bookings.id / lounge_bookings.id / refunds.id` | YES | Polymorphic source entity keyed by wallet_transactions.reference_type |
| 65 | `wallet_transactions` | `wallet_id` | **FR** | `company_wallet.id / users.wallet_id / wallets_passenger.id` | NO | Target wallet UUID (company treasury or payee/passenger wallet) |
| 66 | `wallets_passenger` | `user_id` | **FR** | `users.id` | NO | Passenger owning the e-wallet (UNIQUE) |

---

## Section 4: PostgreSQL Custom Enum Types

| # | Enum Type Name | Allowed Values |
| :---: | :--- | :--- |
| 1 | `background_check_status` | `pending`, `cleared`, `failed` |
| 2 | `booking_intent_status` | `held`, `payment_pending`, `confirming`, `confirmed`, `expired`, `cancelled`, `confirmation_failed`, `refund_initiated`, `refunded` |
| 3 | `core_service_type` | `bus`, `lounge` |
| 4 | `device_type` | `android`, `ios`, `web`, `unknown` |
| 5 | `employment_status` | `active`, `inactive`, `suspended`, `terminated`, `pending` |
| 6 | `intent_payment_status` | `pending`, `processing`, `success`, `failed`, `refunded` |
| 7 | `lounge_booking_delivery_preference` | `on_check_in`, `on_check_out`, `specific_time`, `on_request` |
| 8 | `lounge_booking_pre_order_status` | `pending`, `confirmed`, `preparing`, `ready`, `delivered`, `cancelled` |
| 9 | `lounge_booking_status` | `pending`, `confirmed`, `checked_in`, `in_lounge`, `checked_out`, `completed`, `cancelled`, `no_show` |
| 10 | `lounge_driver_status` | `active`, `inactive` |
| 11 | `lounge_location_status` | `active`, `inactive` |
| 12 | `lounge_order_item_status` | `pending`, `confirmed`, `preparing`, `ready`, `served`, `cancelled` |
| 13 | `lounge_order_payment_status` | `pending`, `paid`, `failed`, `refunded`, `partial` |
| 14 | `lounge_order_status` | `pending`, `confirmed`, `preparing`, `ready`, `served`, `completed`, `cancelled` |
| 15 | `lounge_owner_registration_step` | `phone_verified`, `profile_submitted`, `lounge_added`, `completed` |
| 16 | `lounge_owner_verification_status` | `pending`, `approved`, `rejected`, `suspended` |
| 17 | `lounge_product_stock_status` | `in_stock`, `low_stock`, `out_of_stock`, `discontinued`, `made_to_order` |
| 18 | `lounge_product_type` | `product`, `service`, `package`, `combo`, `Other`, `other` |
| 19 | `lounge_staff_approval_status` | `pending`, `approved`, `declined` |
| 20 | `lounge_staff_employment_status` | `active`, `terminated`, `suspended`, `pending` |
| 21 | `lounge_status` | `pending`, `approved`, `suspended`, `rejected` |
| 22 | `lounge_transport_type` | `user_to_lounge`, `user_to_location` |
| 23 | `lounge_vehicle_type` | `three_wheeler`, `car`, `van` |
| 24 | `payment_event_source` | `backend`, `payable_webhook`, `payable_api`, `user`, `system` |
| 25 | `payment_event_type` | `payment_initiated`, `payment_response`, `webhook_received`, `status_check_request`, `status_check_response`, `payment_success`, `payment_failed`, `payment_cancelled`, `booking_confirmed`, `booking_confirmation_failed`, `refund_initiated`, `refund_completed`, `partial_refund`, `chargeback_received`, `chargeback_won`, `chargeback_lost`, `reconciliation_mismatch`, `error` |
| 26 | `rate_type` | `hourly_rate`, `daily_rate`, `fixed_rate` |
| 27 | `staff_type` | `driver`, `conductor` |
| 28 | `staff_verification_status` | `pending`, `approved`, `rejected` |
| 29 | `transport_types` | `three-wheeler`, `van`, `car` |
| 30 | `user_status` | `active`, `inactive`, `suspended`, `pending` |
| 31 | `verification_status` | `pending`, `verified`, `rejected`, `suspended` |

---

## Section 5: Full Column-by-Column Table Layouts

Each table below is grouped by functional domain and presents every column in `ordinal_position` order directly from PostgreSQL `information_schema` & `pg_constraint`.

### 1. Users, Auth & Admin RBAC

#### Table: `admin_refresh_tokens`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Stores hashed JWT refresh tokens and device metadata for Admin Dashboard sessions.
- **Primary Key:** `id`
- **Unique Constraints:** `(token_hash)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `admin_user_id` | `uuid` | NO | — | FK -> `admin_users.id` | — |
| 3 | `token_hash` | `varchar(255)` | NO | — | UQ | — |
| 4 | `device_id` | `varchar(255)` | YES | — | — | — |
| 5 | `device_type` | `varchar(50)` | YES | — | — | — |
| 6 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 7 | `user_agent` | `text` | YES | — | — | — |
| 8 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `expires_at` | `timestamptz` | NO | — | — | — |
| 10 | `last_used_at` | `timestamptz` | YES | — | — | — |
| 11 | `revoked` | `boolean` | YES | `false` | — | — |
| 12 | `revoked_at` | `timestamptz` | YES | — | — | — |

#### Table: `admin_users`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Stores Admin Dashboard accounts with hierarchical RBAC roles (super_admin, supervisor, admin), scopes, and JSON permissions.
- **Primary Key:** `id`
- **Unique Constraints:** `(email)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `email` | `varchar(255)` | NO | — | UQ | `(((email)::text ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'::text))` |
| 3 | `password_hash` | `varchar(255)` | NO | — | — | — |
| 4 | `full_name` | `varchar(255)` | NO | — | — | — |
| 5 | `is_active` | `boolean` | YES | `true` | — | — |
| 6 | `last_login_at` | `timestamptz` | YES | — | — | — |
| 7 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 8 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `created_by` | `uuid` | YES | — | FK -> `admin_users.id` | — |
| 10 | `function_permissions` | `jsonb` | NO | `'[]'::jsonb` | — | — |
| 11 | `role` | `text` | NO | `'admin'::text` | — | `((role = ANY (ARRAY['super_admin'::text, 'supervisor'::text, 'admin'::text])))` |
| 12 | `app_scope` | `text` | YES | — | — | `(((app_scope = ANY (ARRAY['bus'::text, 'driver'::text, 'lounges'::text, 'passenger'::text])) OR (app_scope ...` |
| 13 | `supervisor_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |

#### Table: `audit_logs`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** System-wide security and mutation audit trail keyed by user and target entity.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `bigint` | NO | `nextval('audit_logs_id_seq'::regclass)` | PK | — |
| 2 | `user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 3 | `action` | `varchar(100)` | NO | — | — | — |
| 4 | `entity_type` | `varchar(50)` | YES | — | — | — |
| 5 | `entity_id` | `uuid` | YES | — | FR -> `users.id / bookings.id / buses.id / (polymorphic)` | Polymorphic target UUID keyed by audit_logs.entity_type |
| 6 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 7 | `user_agent` | `text` | YES | — | — | — |
| 8 | `details` | `jsonb` | YES | — | — | — |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `fcm_tokens`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Firebase Cloud Messaging device push tokens mapped to Supabase Auth user IDs.
- **Primary Key:** `user_id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `user_id` | `uuid` | NO | — | PK; FK -> `auth.users.id` | — |
| 2 | `token` | `text` | NO | — | — | — |
| 3 | `updated_at` | `timestamptz` | NO | `timezone('utc'::text, now())` | — | — |

#### Table: `otp_master`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Admin OTP inspection/audit log synced with OTP generation for operator onboarding support.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `otp` | `text` | NO | — | — | — |
| 3 | `phone` | `text` | YES | — | — | — |
| 4 | `app_name` | `text` | YES | — | — | — |
| 5 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `otp_rate_limits`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Rate-limiting timestamps per phone/identifier to prevent OTP spam.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `integer` | NO | `nextval('otp_rate_limits_id_seq'::regclass)` | PK | — |
| 2 | `identifier` | `varchar(255)` | NO | — | — | — |
| 3 | `identifier_type` | `varchar(20)` | NO | — | — | — |
| 4 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `otp_verifications`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Active and historical SMS OTP verification codes, expiry times, and attempt counters.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `integer` | NO | `nextval('otp_verifications_id_seq'::regclass)` | PK | — |
| 2 | `phone` | `varchar(15)` | NO | — | — | — |
| 3 | `otp_code` | `varchar(6)` | NO | — | — | — |
| 4 | `purpose` | `varchar(50)` | YES | `'login'::character varying` | — | — |
| 5 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 6 | `expires_at` | `timestamptz` | NO | — | — | — |
| 7 | `verified` | `boolean` | YES | `false` | — | — |
| 8 | `verified_at` | `timestamptz` | YES | — | — | — |
| 9 | `attempts` | `integer` | YES | `0` | — | — |
| 10 | `max_attempts` | `integer` | YES | `3` | — | — |
| 11 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 12 | `user_agent` | `text` | YES | — | — | — |

#### Table: `refresh_tokens`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Stores hashed JWT refresh tokens and device bindings for mobile app user sessions.
- **Primary Key:** `id`
- **Unique Constraints:** `(token_hash)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `token_hash` | `varchar(256)` | NO | — | UQ | — |
| 4 | `device_id` | `varchar(255)` | YES | — | — | — |
| 5 | `device_type` | `device_type` (ENUM) | YES | — | — | — |
| 6 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 7 | `user_agent` | `text` | YES | — | — | — |
| 8 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `expires_at` | `timestamptz` | NO | — | — | — |
| 10 | `last_used_at` | `timestamptz` | YES | — | — | — |
| 11 | `revoked` | `boolean` | YES | `false` | — | — |
| 12 | `revoked_at` | `timestamptz` | YES | — | — | — |

#### Table: `user_saved_cards`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Tokenized customer payment cards saved via PayHere for faster future checkouts.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FR -> `users.id` | User owning the saved gateway payment token |
| 3 | `card_brand` | `varchar(20)` | NO | — | — | — |
| 4 | `card_holder_name` | `varchar(100)` | YES | — | — | — |
| 5 | `card_last_four` | `varchar(4)` | NO | — | — | — |
| 6 | `expiry_month` | `varchar(2)` | NO | — | — | — |
| 7 | `expiry_year` | `varchar(2)` | NO | — | — | — |
| 8 | `gateway_customer_token` | `text` | NO | — | — | — |
| 9 | `gateway_name` | `varchar(30)` | YES | `'payhere'::character varying` | — | — |
| 10 | `is_default` | `boolean` | YES | `false` | — | — |
| 11 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 12 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `user_sessions`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Active mobile/web device sessions tracking FCM/OneSignal push IDs and last activity.
- **Primary Key:** `id`
- **Unique Constraints:** `(user_id, device_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | UQ(user_id,device_id); FK -> `users.id` | — |
| 3 | `device_id` | `varchar(255)` | NO | — | UQ(user_id,device_id) | — |
| 4 | `device_type` | `device_type` (ENUM) | NO | — | — | — |
| 5 | `device_model` | `varchar(100)` | YES | — | — | — |
| 6 | `app_version` | `varchar(20)` | YES | — | — | — |
| 7 | `os_version` | `varchar(20)` | YES | — | — | — |
| 8 | `fcm_token` | `varchar(512)` | YES | — | — | — |
| 9 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 10 | `location_permission` | `boolean` | YES | `false` | — | — |
| 11 | `notification_permission` | `boolean` | YES | `false` | — | — |
| 12 | `last_activity_at` | `timestamptz` | YES | `now()` | — | — |
| 13 | `is_active` | `boolean` | YES | `true` | — | — |
| 14 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 15 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 16 | `onesignal_player_id` | `text` | YES | — | — | — |

#### Table: `users`
- **Domain:** 1. Users, Auth & Admin RBAC
- **Purpose:** Core shared identity table for all mobile/platform users (passengers, bus owners, drivers, conductors, lounge owners/staff).
- **Primary Key:** `id`
- **Unique Constraints:** `(email)`; `(nic)`; `(phone)`; `(wallet_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `phone` | `varchar(15)` | NO | — | UQ | — |
| 3 | `email` | `varchar(255)` | YES | — | UQ | — |
| 4 | `first_name` | `varchar(100)` | YES | — | — | — |
| 5 | `last_name` | `varchar(100)` | YES | — | — | — |
| 6 | `nic` | `varchar(20)` | YES | — | UQ | — |
| 7 | `date_of_birth` | `date` | YES | — | — | — |
| 8 | `address` | `text` | YES | — | — | — |
| 9 | `city` | `varchar(100)` | YES | — | — | — |
| 10 | `postal_code` | `varchar(20)` | YES | — | — | — |
| 11 | `roles` | `text[]` | YES | `ARRAY['passenger'::text]` | — | — |
| 12 | `profile_photo_url` | `text` | YES | — | — | — |
| 13 | `profile_completed` | `boolean` | YES | `false` | — | — |
| 14 | `status` | `user_status` (ENUM) | YES | `'pending'::user_status` | — | — |
| 15 | `phone_verified` | `boolean` | YES | `false` | — | — |
| 16 | `email_verified` | `boolean` | YES | `false` | — | — |
| 17 | `last_login_at` | `timestamptz` | YES | — | — | — |
| 18 | `metadata` | `jsonb` | YES | — | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 21 | `function_permissions` | `jsonb` | NO | `'[]'::jsonb` | — | — |
| 22 | `gender` | `text` | YES | `'other'::text` | — | — |
| 23 | `wallet_id` | `uuid` | NO | `uuid_generate_v4()` | UQ; FR -> `wallet_transactions.wallet_id` | Unique payee/user wallet identifier referenced by wallet_transactions |

### 2. Fleet, Operators & Staff

#### Table: `approval_requests`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Generic workflow queue tracking pending/approved/rejected verification requests across entity types.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `entity_type` | `varchar(50)` | NO | — | — | — |
| 3 | `entity_id` | `uuid` | NO | — | FR -> `bus_owners.id / buses.id / bus_staff.id / lounge_owners.id / lounges.id` | Polymorphic UUID keyed by approval_requests.entity_type |
| 4 | `title` | `varchar(255)` | NO | — | — | — |
| 5 | `summary` | `text` | YES | — | — | — |
| 6 | `requested_by` | `varchar(255)` | YES | — | — | — |
| 7 | `requested_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 8 | `status` | `varchar(50)` | NO | `'pending'::character varying` | — | — |
| 9 | `action_taken_by` | `uuid` | YES | — | FR -> `admin_users.id / users.id` | Actor UUID who approved or rejected the request |
| 10 | `action_notes` | `text` | YES | — | — | — |
| 11 | `action_taken_at` | `timestamptz` | YES | — | — | — |
| 12 | `fields` | `jsonb` | YES | — | — | — |
| 13 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 14 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `bus_fuel_logs`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Fuel refill receipts, odometer readings, and cost logs recorded for fleet buses.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `bus_id` | `uuid` | NO | — | FK -> `buses.id` | — |
| 3 | `staff_id` | `uuid` | NO | — | FK -> `bus_staff.id` | — |
| 4 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 5 | `date` | `date` | NO | `CURRENT_DATE` | — | — |
| 6 | `fuel_type` | `varchar(20)` | NO | `'diesel'::character varying` | — | — |
| 7 | `liters` | `numeric(10,2)` | NO | — | — | `((liters > (0)::numeric))` |
| 8 | `cost_per_liter` | `numeric(10,2)` | YES | — | — | — |
| 9 | `total_cost` | `numeric(12,2)` | NO | — | — | `((total_cost >= (0)::numeric))` |
| 10 | `odometer_reading` | `integer` | YES | — | — | — |
| 11 | `station_name` | `varchar(255)` | YES | — | — | — |
| 12 | `notes` | `text` | YES | — | — | — |
| 13 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 14 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `bus_maintenance_logs`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Maintenance, repair, and service history logs with costs and odometer records per bus.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `bus_id` | `uuid` | NO | — | FK -> `buses.id` | — |
| 3 | `staff_id` | `uuid` | NO | — | FK -> `bus_staff.id` | — |
| 4 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 5 | `date` | `date` | NO | `CURRENT_DATE` | — | — |
| 6 | `maintenance_type` | `varchar(50)` | NO | — | — | — |
| 7 | `description` | `text` | NO | — | — | — |
| 8 | `total_cost` | `numeric(12,2)` | NO | — | — | `((total_cost >= (0)::numeric))` |
| 9 | `vendor_name` | `varchar(255)` | YES | — | — | — |
| 10 | `odometer_reading` | `integer` | YES | — | — | — |
| 11 | `next_service_due_km` | `integer` | YES | — | — | — |
| 12 | `next_service_due_date` | `date` | YES | — | — | — |
| 13 | `notes` | `text` | YES | — | — | — |
| 14 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 15 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `bus_owner_notifications`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** In-app notification inbox for bus owners (staff requests, approvals, alerts).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 3 | `type` | `varchar(50)` | NO | — | — | — |
| 4 | `title` | `varchar(255)` | NO | — | — | — |
| 5 | `message` | `text` | NO | — | — | — |
| 6 | `metadata` | `jsonb` | YES | `'{}'::jsonb` | — | — |
| 7 | `is_read` | `boolean` | NO | `false` | — | — |
| 8 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `read_at` | `timestamptz` | YES | — | — | — |

#### Table: `bus_owner_pricing_agreements`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Records which dynamic Special Assistance & pricing option each bus owner accepted.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 3 | `pricing_id` | `uuid` | NO | — | FK -> `bus_service_pricing.id` | — |
| 4 | `accepted_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 5 | `status` | `varchar(20)` | NO | `'active'::character varying` | — | `((status::text = ANY (ARRAY['active', 'ended', 'cancelled'])))` |
| 6 | `accepted_at` | `timestamptz` | NO | `now()` | — | — |
| 7 | `effective_from` | `timestamptz` | NO | `now()` | — | — |
| 8 | `ended_at` | `timestamptz` | YES | — | — | — |
| 9 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 10 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `bus_owners`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Bus operator/company profiles, licenses, verification documents, and PayHere bank account details.
- **Primary Key:** `id`
- **Unique Constraints:** `(license_number)`; `(user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | YES | — | UQ; FK -> `users.id` | — |
| 3 | `company_name` | `varchar(255)` | YES | — | — | — |
| 4 | `license_number` | `varchar(100)` | YES | — | UQ | — |
| 5 | `contact_person` | `varchar(255)` | YES | — | — | — |
| 6 | `address` | `text` | YES | — | — | — |
| 7 | `city` | `varchar(100)` | YES | — | — | — |
| 8 | `state` | `varchar(100)` | YES | — | — | — |
| 9 | `country` | `varchar(100)` | YES | `'Sri Lanka'::character varying` | — | — |
| 10 | `postal_code` | `varchar(20)` | YES | — | — | — |
| 11 | `verification_status` | `verification_status` (ENUM) | YES | `'pending'::verification_status` | — | — |
| 12 | `verification_documents` | `jsonb` | YES | — | — | — |
| 13 | `business_email` | `varchar(255)` | YES | — | — | — |
| 14 | `business_phone` | `varchar(20)` | YES | — | — | — |
| 15 | `tax_id` | `varchar(50)` | YES | — | — | — |
| 16 | `bank_account_details` | `jsonb` | YES | — | — | — |
| 17 | `total_buses` | `integer` | YES | `0` | — | — |
| 18 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 19 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `profile_completed` | `boolean` | YES | `false` | — | — |
| 21 | `identity_or_incorporation_no` | `varchar(100)` | YES | — | — | — |

#### Table: `bus_seat_layout_seats`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Individual seat coordinates (row, position, window/aisle flags) belonging to a seat layout template.
- **Primary Key:** `id`
- **Unique Constraints:** `(template_id, row_number, position)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `template_id` | `uuid` | NO | — | UQ(template_id,row_number,position); FK -> `bus_seat_layout_templates.id` | — |
| 3 | `row_number` | `integer` | NO | — | UQ(template_id,row_number,position) | `((row_number > 0))` |
| 4 | `row_label` | `varchar(10)` | NO | — | — | — |
| 5 | `position` | `integer` | NO | — | UQ(template_id,row_number,position) | — |
| 6 | `seat_number` | `varchar(20)` | NO | — | — | — |
| 7 | `is_window_seat` | `boolean` | YES | `false` | — | — |
| 8 | `is_aisle_seat` | `boolean` | YES | `false` | — | — |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bus_seat_layout_templates`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Reusable bus seating layout templates created by admins.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `template_name` | `varchar(255)` | NO | — | — | — |
| 3 | `total_rows` | `integer` | NO | — | — | `(((total_rows > 0) AND (total_rows <= 20)))` |
| 4 | `total_seats` | `integer` | NO | `0` | — | `((total_seats >= 0))` |
| 5 | `description` | `text` | YES | — | — | — |
| 6 | `is_active` | `boolean` | YES | `true` | — | — |
| 7 | `created_by` | `uuid` | NO | — | FK -> `admin_users.id` | — |
| 8 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bus_service_pricing`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Admin-managed Special Assistance tiers & fixed LKR per-trip pricing options for bus owners.
- **Primary Key:** `id`
- **Unique Constraints:** `(plan_code, version)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `plan_code` | `varchar(50)` | NO | — | UQ(plan_code,version) | — |
| 3 | `plan_name` | `varchar(100)` | NO | — | — | — |
| 4 | `description` | `text` | YES | — | — | — |
| 5 | `price_per_trip` | `numeric(12,2)` | NO | — | — | `((price_per_trip >= (0)::numeric))` |
| 6 | `assistance_level` | `varchar(30)` | NO | `'standard'::character varying` | — | `((assistance_level::text = ANY (ARRAY['basic', 'standard', 'comprehensive'])))` |
| 7 | `assistance_features` | `jsonb` | NO | `'[]'::jsonb` | — | — |
| 8 | `version` | `integer` | NO | `1` | UQ(plan_code,version) | — |
| 9 | `status` | `varchar(20)` | NO | `'draft'::character varying` | — | `((status::text = ANY (ARRAY['draft', 'published', 'retired'])))` |
| 10 | `created_by_admin_id` | `uuid` | NO | — | FK -> `admin_users.id` | — |
| 11 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 12 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `bus_staff`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Driver and conductor profiles, driving licenses, experience, and verification states.
- **Primary Key:** `id`
- **Unique Constraints:** `(user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | UQ; FK -> `users.id` | — |
| 4 | `staff_type` | `staff_type` (ENUM) | NO | — | — | — |
| 5 | `license_number` | `varchar(100)` | YES | — | — | — |
| 6 | `license_expiry_date` | `date` | YES | — | — | — |
| 8 | `experience_years` | `integer` | YES | `0` | — | — |
| 9 | `emergency_contact` | `varchar(20)` | YES | — | — | — |
| 10 | `emergency_contact_name` | `varchar(255)` | YES | — | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 23 | `profile_completed` | `boolean` | YES | `false` | — | — |
| 24 | `verification_notes` | `text` | YES | — | — | — |
| 25 | `verified_at` | `timestamptz` | YES | — | — | — |
| 26 | `verified_by` | `uuid` | YES | — | FK -> `users.id` | — |
| 27 | `first_name` | `varchar` | YES | — | — | — |
| 28 | `last_name` | `varchar` | YES | — | — | — |
| 29 | `is_verified` | `boolean` | YES | `false` | — | — |
| 31 | `verification_status` | `staff_verification_status` (ENUM) | YES | `'pending'::staff_verification_status` | — | — |
| 32 | `nic_front_url` | `text` | YES | — | — | — |
| 33 | `nic_back_url` | `text` | YES | — | — | — |
| 34 | `license_front_url` | `text` | YES | — | — | — |
| 35 | `license_back_url` | `text` | YES | — | — | — |

#### Table: `bus_staff_employment`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Employment history linking drivers/conductors to bus owners with status, salary, and ratings.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `staff_id` | `uuid` | NO | — | FK -> `bus_staff.id` | — |
| 3 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 4 | `employment_status` | `varchar` | NO | `'active'::character varying` | — | `(((employment_status)::text = ANY ((ARRAY['pending'::character varying, 'active'::character varying, 'inact...` |
| 5 | `hire_date` | `date` | NO | `CURRENT_DATE` | — | — |
| 6 | `termination_date` | `date` | YES | — | — | `(((termination_date IS NULL) OR (termination_date >= hire_date)))` |
| 7 | `termination_reason` | `text` | YES | — | — | — |
| 8 | `salary_amount` | `numeric` | YES | — | — | `(((salary_amount IS NULL) OR (salary_amount >= (0)::numeric)))` |
| 9 | `performance_rating` | `numeric` | YES | `5.00` | — | `(((performance_rating >= 0.00) AND (performance_rating <= 5.00)))` |
| 10 | `total_trips_completed` | `integer` | YES | `0` | — | — |
| 11 | `is_current` | `boolean` | NO | `true` | — | — |
| 12 | `notes` | `text` | YES | — | — | — |
| 13 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 14 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `buses`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Registered fleet vehicles linked to a bus owner, route permit, and seat layout template.
- **Primary Key:** `id`
- **Unique Constraints:** `(license_plate)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 3 | `permit_id` | `uuid` | NO | — | FK -> `route_permits.id` | — |
| 4 | `bus_number` | `varchar(50)` | NO | — | — | — |
| 5 | `license_plate` | `varchar(20)` | NO | — | UQ | — |
| 6 | `bus_type` | `varchar(20)` | NO | — | — | — |
| 8 | `manufacturing_year` | `integer` | YES | — | — | `(((manufacturing_year >= 1900) AND ((manufacturing_year)::numeric <= (EXTRACT(year FROM CURRENT_DATE) + (1)...` |
| 9 | `last_maintenance_date` | `date` | YES | — | — | — |
| 10 | `insurance_expiry` | `date` | YES | — | — | — |
| 11 | `status` | `varchar(20)` | NO | `'active'::character varying` | — | `(((status)::text = ANY ((ARRAY['active'::character varying, 'maintenance'::character varying, 'inactive'::c...` |
| 12 | `has_wifi` | `boolean` | NO | `false` | — | — |
| 13 | `has_ac` | `boolean` | NO | `false` | — | — |
| 14 | `has_charging_ports` | `boolean` | NO | `false` | — | — |
| 15 | `has_entertainment` | `boolean` | NO | `false` | — | — |
| 16 | `has_refreshments` | `boolean` | NO | `false` | — | — |
| 17 | `created_at` | `timestamp` | NO | `now()` | — | — |
| 18 | `updated_at` | `timestamp` | NO | `now()` | — | — |
| 19 | `seat_layout_id` | `uuid` | YES | — | FK -> `bus_seat_layout_templates.id` | — |

#### Table: `staff_bank_details`
- **Domain:** 2. Fleet, Operators & Staff
- **Purpose:** Verified bank account details for drivers and conductors receiving automated settlement payouts.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `staff_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 4 | `bank_name` | `text` | NO | — | — | — |
| 5 | `bank_code` | `text` | YES | — | — | — |
| 6 | `branch_name` | `text` | NO | — | — | — |
| 7 | `branch_code` | `text` | YES | — | — | — |
| 8 | `account_number` | `text` | NO | — | — | — |
| 9 | `account_holder_name` | `text` | NO | — | — | — |
| 10 | `account_type` | `text` | YES | `'savings'::text` | — | — |
| 11 | `is_default` | `boolean` | YES | `true` | — | — |
| 12 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 13 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

### 3. Routes, Schedules & Telemetry

#### Table: `active_trips`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Tracks live telemetry, GPS coordinates, current/next stop, speed, and passenger count of ongoing trips.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `scheduled_trip_id` | `uuid` | NO | — | FK -> `scheduled_trips.id` | — |
| 3 | `bus_id` | `uuid` | NO | — | FK -> `buses.id` | — |
| 4 | `permit_id` | `uuid` | NO | — | FK -> `route_permits.id` | — |
| 5 | `driver_id` | `uuid` | NO | — | FK -> `bus_staff.id` | — |
| 6 | `conductor_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 7 | `current_latitude` | `numeric(10,8)` | YES | — | — | — |
| 8 | `current_longitude` | `numeric(11,8)` | YES | — | — | — |
| 9 | `last_location_update` | `timestamptz` | YES | — | — | — |
| 10 | `current_speed_kmh` | `numeric(5,2)` | YES | — | — | — |
| 11 | `heading` | `numeric(5,2)` | YES | — | — | — |
| 12 | `current_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 13 | `next_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 14 | `stops_completed` | `uuid[]` | YES | — | — | — |
| 15 | `actual_departure_time` | `timestamptz` | YES | — | — | — |
| 16 | `estimated_arrival_time` | `timestamptz` | YES | — | — | — |
| 17 | `actual_arrival_time` | `timestamptz` | YES | — | — | — |
| 18 | `status` | `varchar` | NO | `'not_started'::character varying` | — | `(((status)::text = ANY ((ARRAY['not_started'::character varying, 'in_transit'::character varying, 'at_stop'...` |
| 19 | `current_passenger_count` | `integer` | YES | `0` | — | — |
| 20 | `tracking_device_id` | `varchar` | YES | — | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bus_owner_routes`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Custom route definitions created by bus owners selecting stops along a master route and direction (UP/DOWN).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 3 | `master_route_id` | `uuid` | NO | — | FK -> `master_routes.id` | — |
| 4 | `custom_route_name` | `varchar(255)` | NO | — | — | — |
| 5 | `direction` | `varchar(10)` | NO | — | — | `(((direction)::text = ANY ((ARRAY['UP'::character varying, 'DOWN'::character varying])::text[])))` |
| 6 | `selected_stop_ids` | `uuid[]` | NO | — | FR -> `master_route_stops.id[]` | Ordered UUID array of master_route_stops IDs; `((array_length(selected_stop_ids, 1) >= 2))` |
| 7 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 8 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `current_locations`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Real-time simulated or tracked route point coordinates for animated trip route progress.
- **Primary Key:** `trip_id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `trip_id` | `uuid` | NO | `gen_random_uuid()` | PK; FR -> `active_trips.id / scheduled_trips.id` | Primary key serving as logical trip reference |
| 2 | `route_id` | `uuid` | NO | — | FK -> `master_routes.id` | — |
| 3 | `route_name` | `varchar(255)` | NO | — | — | — |
| 4 | `current_point_index` | `integer` | NO | `0` | — | — |
| 5 | `current_latitude` | `numeric(10,8)` | NO | — | — | — |
| 6 | `current_longitude` | `numeric(11,8)` | NO | — | — | — |
| 7 | `total_points` | `integer` | NO | — | — | — |
| 8 | `speed_multiplier` | `integer` | NO | `1` | — | — |
| 9 | `is_animating` | `boolean` | NO | `false` | — | — |
| 10 | `progress_percentage` | `numeric(5,2)` | NO | `0.00` | — | — |
| 11 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 12 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `eta_predictions`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Real-time ETA calculation snapshots and actual arrival tracking for active trips to stops and lounges.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `active_trip_id` | `uuid` | NO | — | FK -> `active_trips.id` | — |
| 3 | `lounge_id` | `uuid` | YES | — | FK -> `lounges.id` | `(((((prediction_type)::text = 'lounge'::text) AND (lounge_id IS NOT NULL) AND (stop_id IS NULL)) OR (((pred...` |
| 4 | `stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | `(((((prediction_type)::text = 'lounge'::text) AND (lounge_id IS NOT NULL) AND (stop_id IS NULL)) OR (((pred...` |
| 5 | `prediction_type` | `varchar(20)` | NO | — | — | `(((((prediction_type)::text = 'lounge'::text) AND (lounge_id IS NOT NULL) AND (stop_id IS NULL)) OR (((pred...`; `(((prediction_type)::text = ANY ((ARRAY['lounge'::character varying, 'stop'::character varying, 'destinatio...` |
| 6 | `predicted_at` | `timestamptz` | NO | `now()` | — | — |
| 7 | `predicted_arrival_time` | `timestamptz` | NO | — | — | — |
| 8 | `current_location_lat` | `numeric(10,7)` | YES | — | — | — |
| 9 | `current_location_lng` | `numeric(10,7)` | YES | — | — | — |
| 10 | `distance_remaining_km` | `numeric(8,3)` | YES | — | — | `(((distance_remaining_km IS NULL) OR (distance_remaining_km >= (0)::numeric)))` |
| 11 | `actual_arrival_time` | `timestamptz` | YES | — | — | — |
| 12 | `calculation_method` | `varchar(20)` | NO | — | — | `(((calculation_method)::text = ANY ((ARRAY['baseline'::character varying, 'historical'::character varying, ...` |
| 13 | `context_data` | `jsonb` | YES | — | — | — |
| 14 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `master_route_stops`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Ordered bus stops with geo-coordinates and arrival time offsets along each master route.
- **Primary Key:** `id`
- **Unique Constraints:** `(master_route_id, stop_order)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `master_route_id` | `uuid` | NO | — | UQ(master_route_id,stop_order); FK -> `master_routes.id` | — |
| 3 | `stop_name` | `varchar` | NO | — | — | — |
| 4 | `stop_order` | `integer` | NO | — | UQ(master_route_id,stop_order) | — |
| 5 | `latitude` | `numeric(10,8)` | YES | — | — | — |
| 6 | `longitude` | `numeric(11,8)` | YES | — | — | — |
| 7 | `arrival_time_offset_minutes` | `integer` | YES | — | — | — |
| 8 | `is_major_stop` | `boolean` | YES | `false` | — | — |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `master_routes`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Master intercity/regional bus route registry with route numbers, origin/destination cities, and polylines.
- **Primary Key:** `id`
- **Unique Constraints:** `(route_number)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `route_number` | `varchar` | NO | — | UQ | — |
| 3 | `route_name` | `varchar` | NO | — | — | — |
| 4 | `origin_city` | `varchar` | NO | — | — | — |
| 5 | `destination_city` | `varchar` | NO | — | — | — |
| 6 | `total_distance_km` | `numeric(8,2)` | YES | — | — | — |
| 7 | `estimated_duration_minutes` | `integer` | YES | — | — | — |
| 8 | `encoded_polyline` | `text` | YES | — | — | — |
| 9 | `is_active` | `boolean` | YES | `true` | — | — |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `route_permits`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Government-issued route permits authorizing a bus owner's vehicle registration on a master route.
- **Primary Key:** `id`
- **Unique Constraints:** `(permit_number, bus_owner_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | UQ(permit_number,bus_owner_id); FK -> `bus_owners.id` | — |
| 3 | `permit_number` | `varchar(100)` | NO | — | UQ(permit_number,bus_owner_id) | — |
| 4 | `bus_registration_number` | `varchar(50)` | NO | — | — | — |
| 8 | `via` | `text[]` | YES | — | — | — |
| 9 | `approved_fare` | `numeric(10,2)` | NO | — | — | `((approved_fare > (0)::numeric))` |
| 10 | `issue_date` | `date` | NO | — | — | — |
| 11 | `expiry_date` | `date` | NO | — | — | `((expiry_date > issue_date))` |
| 12 | `status` | `verification_status` (ENUM) | YES | `'pending'::verification_status` | — | — |
| 13 | `verification_documents` | `jsonb` | YES | — | — | — |
| 14 | `notes` | `text` | YES | — | — | — |
| 15 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 16 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 18 | `master_route_id` | `uuid` | NO | — | FK -> `master_routes.id` | — |
| 21 | `permit_type` | `varchar` | YES | `'regular'::character varying` | — | — |
| 22 | `max_trips_per_day` | `integer` | YES | — | — | — |
| 23 | `allowed_bus_types` | `text[]` | YES | — | — | — |
| 24 | `restrictions` | `text` | YES | — | — | — |
| 25 | `verified_at` | `timestamptz` | YES | — | — | — |
| 26 | `permit_document_url` | `text` | YES | — | — | — |
| 27 | `approved_seating_capacity` | `integer` | YES | — | — | `(((approved_seating_capacity IS NULL) OR (approved_seating_capacity > 0)))` |

#### Table: `route_segments`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Directed graph segments between consecutive stops/lounges used for ETA and speed telemetry.
- **Primary Key:** `id`
- **Unique Constraints:** `(master_route_id, segment_order)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `master_route_id` | `uuid` | NO | — | UQ(master_route_id,segment_order); FK -> `master_routes.id` | — |
| 3 | `start_point_type` | `varchar(20)` | NO | — | — | `(((start_point_type)::text = ANY ((ARRAY['stop'::character varying, 'lounge'::character varying, 'origin'::...` |
| 4 | `start_point_id` | `uuid` | YES | — | FR -> `master_route_stops.id / lounges.id` | Polymorphic start node keyed by start_point_type |
| 5 | `end_point_type` | `varchar(20)` | NO | — | — | `(((end_point_type)::text = ANY ((ARRAY['stop'::character varying, 'lounge'::character varying, 'destination...` |
| 6 | `end_point_id` | `uuid` | YES | — | FR -> `master_route_stops.id / lounges.id` | Polymorphic end node keyed by end_point_type |
| 7 | `segment_order` | `integer` | NO | — | UQ(master_route_id,segment_order) | `((segment_order > 0))` |
| 8 | `start_latitude` | `numeric(10,7)` | NO | — | — | — |
| 9 | `start_longitude` | `numeric(10,7)` | NO | — | — | — |
| 10 | `end_latitude` | `numeric(10,7)` | NO | — | — | — |
| 11 | `end_longitude` | `numeric(10,7)` | NO | — | — | — |
| 12 | `distance_km` | `numeric(8,3)` | NO | — | — | `((distance_km > (0)::numeric))` |
| 13 | `baseline_duration_minutes` | `integer` | NO | — | — | `((baseline_duration_minutes > 0))` |
| 14 | `baseline_speed_kmh` | `numeric(5,2)` | YES | `40.0` | — | `((baseline_speed_kmh > (0)::numeric))` |
| 15 | `road_type` | `varchar(20)` | YES | — | — | `(((road_type)::text = ANY ((ARRAY['HIGHWAY'::character varying, 'EXPRESSWAY'::character varying, 'ARTERIAL'...` |
| 16 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 17 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `scheduled_trips`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Concrete dated bus trip instances generated from trip schedules with assigned crew and bookability.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `trip_schedule_id` | `uuid` | YES | — | FK -> `trip_schedules.id` | — |
| 3 | `permit_id` | `uuid` | YES | — | FK -> `route_permits.id` | — |
| 8 | `assigned_driver_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 9 | `assigned_conductor_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 10 | `is_bookable` | `boolean` | YES | `false` | — | `(((is_bookable = false) OR ((is_bookable = true) AND (seat_layout_id IS NOT NULL))))` |
| 14 | `base_fare` | `numeric(10,2)` | YES | — | — | — |
| 15 | `status` | `varchar` | NO | `'scheduled'::character varying` | — | `(((status)::text = ANY ((ARRAY['scheduled'::character varying, 'confirmed'::character varying, 'in_progress...` |
| 16 | `cancellation_reason` | `text` | YES | — | — | — |
| 17 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 23 | `assignment_deadline` | `timestamptz` | YES | — | — | — |
| 25 | `bus_owner_route_id` | `uuid` | YES | — | FK -> `bus_owner_routes.id` | — |
| 26 | `departure_datetime` | `timestamptz` | NO | — | — | — |
| 28 | `estimated_duration_minutes` | `integer` | NO | — | — | — |
| 29 | `ever_published` | `boolean` | NO | `false` | — | — |
| 30 | `seat_layout_id` | `uuid` | YES | — | FK -> `bus_seat_layout_templates.id` | `(((is_bookable = false) OR ((is_bookable = true) AND (seat_layout_id IS NOT NULL))))` |

#### Table: `search_logs`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Analytics log of passenger origin/destination searches and response times.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `from_input` | `text` | YES | — | — | — |
| 3 | `to_input` | `text` | YES | — | — | — |
| 4 | `from_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 5 | `to_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 6 | `results_count` | `integer` | YES | `0` | — | — |
| 7 | `response_time_ms` | `integer` | YES | — | — | — |
| 8 | `user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 9 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `segment_aggregate_stats`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Aggregated statistical travel times (median/p95/avg speed) per route segment by time/day.
- **Primary Key:** `id`
- **Unique Constraints:** `(route_segment_id, time_of_day_category, day_of_week)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `route_segment_id` | `uuid` | NO | — | UQ(route_segment_id,time_of_day_category,day_of_week); FK -> `route_segments.id` | — |
| 3 | `time_of_day_category` | `varchar(20)` | NO | — | UQ(route_segment_id,time_of_day_category,day_of_week) | `(((time_of_day_category)::text = ANY ((ARRAY['early_morning'::character varying, 'morning_peak'::character ...` |
| 4 | `day_of_week` | `varchar(10)` | NO | — | UQ(route_segment_id,time_of_day_category,day_of_week) | `(((day_of_week)::text = ANY ((ARRAY['monday'::character varying, 'tuesday'::character varying, 'wednesday':...` |
| 5 | `avg_duration_minutes` | `numeric(8,2)` | NO | — | — | `((avg_duration_minutes >= (0)::numeric))` |
| 6 | `median_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 7 | `stddev_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 8 | `min_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 9 | `max_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 10 | `p95_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 11 | `avg_speed_kmh` | `numeric(6,2)` | YES | — | — | — |
| 12 | `driver_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 13 | `bus_id` | `uuid` | YES | — | FK -> `buses.id` | — |
| 14 | `is_holiday` | `boolean` | NO | `false` | — | — |
| 15 | `sample_count` | `integer` | NO | — | — | `((sample_count >= 0))` |
| 16 | `last_trip_date` | `date` | YES | — | — | — |
| 17 | `avg_data_quality` | `numeric(3,2)` | YES | — | — | `(((avg_data_quality IS NULL) OR ((avg_data_quality >= (0)::numeric) AND (avg_data_quality <= (1)::numeric))))` |
| 18 | `last_calculated_at` | `timestamptz` | NO | `now()` | — | — |
| 19 | `calculation_window_days` | `integer` | NO | `90` | — | `((calculation_window_days > 0))` |

#### Table: `segment_historical_performance`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Per-trip observed traversal duration, variance, weather, and speed metrics for each segment.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `route_segment_id` | `uuid` | NO | — | FK -> `route_segments.id` | — |
| 3 | `active_trip_id` | `uuid` | YES | — | FK -> `active_trips.id` | — |
| 4 | `scheduled_trip_id` | `uuid` | YES | — | FK -> `scheduled_trips.id` | — |
| 5 | `bus_id` | `uuid` | YES | — | FK -> `buses.id` | — |
| 6 | `driver_id` | `uuid` | YES | — | FK -> `bus_staff.id` | — |
| 7 | `trip_date` | `date` | NO | — | — | — |
| 8 | `segment_start_time` | `timestamptz` | NO | — | — | — |
| 9 | `segment_end_time` | `timestamptz` | NO | — | — | `((segment_end_time > segment_start_time))` |
| 10 | `actual_duration_minutes` | `numeric(8,2)` | NO | — | — | `((actual_duration_minutes >= (0)::numeric))` |
| 11 | `estimated_duration_minutes` | `numeric(8,2)` | YES | — | — | — |
| 12 | `duration_variance_minutes` | `numeric(8,2)` | YES | — | — | — |
| 13 | `average_speed_kmh` | `numeric(5,2)` | YES | — | — | — |
| 14 | `max_speed_kmh` | `numeric(5,2)` | YES | — | — | — |
| 15 | `min_speed_kmh` | `numeric(5,2)` | YES | — | — | — |
| 16 | `stop_count` | `integer` | YES | — | — | `(((stop_count IS NULL) OR (stop_count >= 0)))` |
| 17 | `dwell_time_seconds` | `integer` | YES | — | — | `(((dwell_time_seconds IS NULL) OR (dwell_time_seconds >= 0)))` |
| 18 | `time_of_day_category` | `varchar(20)` | YES | — | — | `(((time_of_day_category IS NULL) OR ((time_of_day_category)::text = ANY ((ARRAY['early_morning'::character ...` |
| 19 | `day_of_week` | `varchar(10)` | YES | — | — | `(((day_of_week IS NULL) OR ((day_of_week)::text = ANY ((ARRAY['monday'::character varying, 'tuesday'::chara...` |
| 20 | `is_holiday` | `boolean` | YES | — | — | — |
| 21 | `weather_condition` | `varchar(20)` | YES | — | — | `(((weather_condition IS NULL) OR ((weather_condition)::text = ANY ((ARRAY['clear'::character varying, 'rain...` |
| 22 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `segment_performance_facts`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Normalized ML/analytics fact table joining segment runs to trip context dimensions.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `route_segment_id` | `uuid` | NO | — | FK -> `route_segments.id` | — |
| 3 | `trip_context_id` | `uuid` | YES | — | FK -> `trip_contexts.id` | — |
| 4 | `segment_start_time` | `timestamptz` | NO | — | — | — |
| 5 | `segment_end_time` | `timestamptz` | NO | — | — | `((segment_end_time > segment_start_time))` |
| 6 | `actual_duration_minutes` | `numeric(8,2)` | NO | — | — | `((actual_duration_minutes >= (0)::numeric))` |
| 7 | `average_speed_kmh` | `numeric(6,2)` | YES | — | — | `(((average_speed_kmh IS NULL) OR (average_speed_kmh >= (0)::numeric)))` |
| 8 | `duration_variance_minutes` | `numeric(8,2)` | YES | — | — | — |
| 9 | `traffic_level` | `varchar(20)` | YES | — | — | `(((traffic_level IS NULL) OR ((traffic_level)::text = ANY ((ARRAY['light'::character varying, 'moderate'::c...` |
| 10 | `recorded_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `trip_contexts`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Environmental and operational dimension record (day, weekend, holiday, weather, load) per trip.
- **Primary Key:** `id`
- **Unique Constraints:** `(active_trip_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `active_trip_id` | `uuid` | NO | — | UQ; FK -> `active_trips.id` | — |
| 3 | `scheduled_trip_id` | `uuid` | YES | — | FK -> `scheduled_trips.id` | — |
| 4 | `trip_date` | `date` | NO | — | — | — |
| 5 | `driver_id` | `uuid` | NO | — | FK -> `bus_staff.id` | — |
| 6 | `bus_id` | `uuid` | NO | — | FK -> `buses.id` | — |
| 7 | `departure_time` | `time` | NO | — | — | — |
| 8 | `time_of_day_category` | `varchar(20)` | NO | — | — | `(((time_of_day_category)::text = ANY ((ARRAY['early_morning'::character varying, 'morning_peak'::character ...` |
| 9 | `day_of_week` | `varchar(10)` | NO | — | — | `(((day_of_week)::text = ANY ((ARRAY['monday'::character varying, 'tuesday'::character varying, 'wednesday':...` |
| 10 | `is_weekend` | `boolean` | NO | `false` | — | — |
| 11 | `is_holiday` | `boolean` | NO | `false` | — | — |
| 12 | `weather_condition` | `varchar(20)` | NO | `'clear'::character varying` | — | `(((weather_condition)::text = ANY ((ARRAY['clear'::character varying, 'rain'::character varying, 'heavy_rai...` |
| 13 | `total_passengers` | `integer` | NO | `0` | — | `((total_passengers >= 0))` |
| 14 | `route_id` | `uuid` | NO | — | FK -> `master_routes.id` | — |
| 15 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `trip_schedules`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Recurring timetable templates (daily/weekly/interval) defined by bus owners for departures and fares.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_owner_id` | `uuid` | NO | — | FK -> `bus_owners.id` | — |
| 5 | `schedule_name` | `varchar` | YES | — | — | — |
| 6 | `recurrence_type` | `varchar` | NO | — | — | `(((recurrence_type)::text = ANY ((ARRAY['daily'::character varying, 'weekly'::character varying, 'interval'...` |
| 9 | `departure_time` | `time` | NO | — | — | — |
| 10 | `base_fare` | `numeric(10,2)` | NO | — | — | `((base_fare > (0)::numeric))` |
| 17 | `is_active` | `boolean` | YES | `true` | — | — |
| 18 | `valid_from` | `date` | YES | — | — | — |
| 19 | `valid_until` | `date` | YES | — | — | — |
| 20 | `notes` | `text` | YES | — | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 28 | `recurrence_interval` | `integer` | YES | — | — | `(((recurrence_interval IS NULL) OR (recurrence_interval > 0)))` |
| 29 | `bus_owner_route_id` | `uuid` | YES | — | FK -> `bus_owner_routes.id` | — |
| 30 | `recurrence_days` | `text` | YES | — | — | — |
| 31 | `specific_dates` | `text` | YES | — | — | — |
| 32 | `estimated_duration_minutes` | `integer` | YES | — | — | — |
| 33 | `permit_id` | `uuid` | YES | — | FK -> `route_permits.id` | — |
| 34 | `bus_id` | `uuid` | YES | — | FK -> `buses.id` | — |

#### Table: `trip_seats`
- **Domain:** 3. Routes, Schedules & Telemetry
- **Purpose:** Real-time seat inventory matrix per scheduled trip (available, held, booked, blocked).
- **Primary Key:** `id`
- **Unique Constraints:** `(scheduled_trip_id, seat_number)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `scheduled_trip_id` | `uuid` | NO | — | UQ(scheduled_trip_id,seat_number); FK -> `scheduled_trips.id` | — |
| 3 | `seat_number` | `varchar` | NO | — | UQ(scheduled_trip_id,seat_number) | — |
| 4 | `seat_type` | `varchar` | YES | `'standard'::character varying` | — | `(((seat_type)::text = ANY ((ARRAY['standard'::character varying, 'window'::character varying, 'aisle'::char...` |
| 5 | `row_number` | `integer` | NO | — | — | — |
| 6 | `position` | `integer` | NO | — | — | — |
| 7 | `seat_price` | `numeric` | NO | `0` | — | `((seat_price >= (0)::numeric))` |
| 8 | `status` | `varchar` | NO | `'available'::character varying` | — | `(((status)::text = ANY ((ARRAY['available'::character varying, 'reserved'::character varying, 'booked'::cha...` |
| 9 | `booking_type` | `varchar` | YES | — | — | `(((booking_type IS NULL) OR ((booking_type)::text = ANY ((ARRAY['app'::character varying, 'phone'::characte...` |
| 10 | `bus_booking_seat_id` | `uuid` | YES | — | FK -> `bus_booking_seats.id` | — |
| 11 | `manual_booking_id` | `uuid` | YES | — | FK -> `manual_seat_bookings.id` | — |
| 12 | `block_reason` | `text` | YES | — | — | — |
| 13 | `blocked_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 14 | `blocked_at` | `timestamptz` | YES | — | — | — |
| 15 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 16 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 17 | `held_by_intent_id` | `uuid` | YES | — | FK -> `booking_intents.id` | — |
| 18 | `held_until` | `timestamptz` | YES | — | — | — |

### 4. Unified Bookings & Payments

#### Table: `booking_intent_legs`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Normalized itinerary legs (outbound/transit/return bus or lounge/transport legs) linked to a booking intent.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_intent_id` | `uuid` | NO | — | FK -> `booking_intents.id` | — |
| 3 | `leg_type` | `varchar(50)` | NO | — | — | `(((leg_type)::text = ANY ((ARRAY['bus_outbound'::character varying, 'bus_transit'::character varying, 'bus_...` |
| 4 | `leg_intent` | `jsonb` | NO | — | — | — |
| 5 | `fare` | `numeric(10,2)` | NO | `0.00` | — | — |
| 6 | `sequence_order` | `smallint` | NO | — | — | — |
| 7 | `bus_booking_id` | `uuid` | YES | — | FR -> `bus_bookings.id` | Populated after payment confirmation for bus legs |
| 8 | `lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings.id` | Populated after payment confirmation for lounge legs |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `booking_intents`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Temporary seat/capacity holds and multi-leg checkout intents prior to payment confirmation.
- **Primary Key:** `id`
- **Unique Constraints:** `(idempotency_key)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `intent_type` | `varchar(50)` | NO | — | — | — |
| 4 | `status` | `varchar(20)` | NO | `'held'::character varying` | — | `(((status)::text = ANY ((ARRAY['held'::character varying, 'payment_pending'::character varying, 'confirming...` |
| 5 | `total_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 6 | `currency` | `varchar(10)` | NO | `'LKR'::character varying` | — | — |
| 7 | `pricing_snapshot` | `jsonb` | YES | — | — | — |
| 8 | `passenger_name` | `varchar(255)` | YES | — | — | — |
| 9 | `passenger_phone` | `varchar(20)` | YES | — | — | — |
| 10 | `expires_at` | `timestamptz` | YES | — | — | — |
| 11 | `confirmed_at` | `timestamptz` | YES | — | — | — |
| 12 | `expired_at` | `timestamptz` | YES | — | — | — |
| 13 | `idempotency_key` | `varchar(255)` | YES | — | UQ | — |
| 14 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 15 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bookings`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Unified master booking record encompassing bus, lounge, and combined itineraries with totals and payment status.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_reference` | `varchar(255)` | NO | — | — | — |
| 3 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 4 | `booking_intent_id` | `uuid` | NO | — | FK -> `booking_intents.id` | — |
| 5 | `booking_type` | `varchar(50)` | NO | — | — | `(((booking_type)::text = ANY ((ARRAY['bus_only'::character varying, 'lounge_only'::character varying, 'bus_...` |
| 6 | `subtotal` | `numeric(10,2)` | NO | `0.00` | — | — |
| 7 | `discount_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 8 | `tax_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 9 | `total_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 10 | `promo_code` | `varchar(50)` | YES | — | — | — |
| 11 | `promo_discount_type` | `varchar(20)` | YES | — | — | — |
| 12 | `promo_discount_value` | `numeric(10,2)` | YES | — | — | — |
| 13 | `payment_status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 14 | `payment_method` | `varchar(50)` | YES | — | — | — |
| 15 | `payment_reference` | `varchar(255)` | YES | — | — | — |
| 16 | `payment_gateway` | `varchar(100)` | YES | — | — | — |
| 17 | `paid_at` | `timestamptz` | YES | — | — | — |
| 18 | `booking_status` | `varchar(20)` | NO | `'pending'::character varying` | — | `(((booking_status)::text = ANY ((ARRAY['pending'::character varying, 'confirmed'::character varying, 'in_pr...` |
| 19 | `passenger_name` | `varchar(255)` | YES | — | — | — |
| 20 | `passenger_phone` | `varchar(20)` | YES | — | — | — |
| 21 | `passenger_email` | `varchar(255)` | YES | — | — | — |
| 22 | `search_from_lounge` | `varchar(255)` | YES | — | — | — |
| 23 | `search_to_lounge` | `varchar(255)` | YES | — | — | — |
| 24 | `qr_code_data` | `varchar(255)` | YES | — | — | — |
| 25 | `qr_generated_at` | `timestamptz` | YES | — | — | — |
| 26 | `confirmed_at` | `timestamptz` | YES | — | — | — |
| 27 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 28 | `completed_at` | `timestamptz` | YES | — | — | — |
| 29 | `cancellation_reason` | `text` | YES | — | — | — |
| 30 | `cancelled_by_user_id` | `uuid` | YES | — | FR -> `users.id` | User who cancelled the unified booking |
| 31 | `booking_source` | `varchar(50)` | NO | `'app'::character varying` | — | — |
| 32 | `device_info` | `jsonb` | YES | — | — | — |
| 33 | `notes` | `text` | YES | — | — | — |
| 34 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 35 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 36 | `is_reviewed` | `boolean` | YES | `false` | — | — |

#### Table: `bus_booking_seats`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Individual seat assignments and passenger demographics linked to a bus booking.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_booking_id` | `uuid` | NO | — | FK -> `bus_bookings.id` | — |
| 3 | `scheduled_trip_id` | `uuid` | NO | — | FR -> `scheduled_trips.id` | Direct trip link for seat lookups (unconstrained in V2) |
| 4 | `trip_seat_id` | `uuid` | YES | — | FR -> `trip_seats.id` | Reserved seat slot in trip_seats (unconstrained in V2) |
| 5 | `passenger_name` | `varchar(255)` | NO | — | — | — |
| 6 | `passenger_phone` | `varchar(20)` | YES | — | — | — |
| 7 | `passenger_email` | `varchar(255)` | YES | — | — | — |
| 8 | `passenger_gender` | `varchar(20)` | YES | — | — | — |
| 9 | `passenger_nic` | `varchar(50)` | YES | — | — | — |
| 10 | `is_primary_passenger` | `boolean` | NO | `false` | — | — |
| 11 | `status` | `varchar(20)` | NO | `'booked'::character varying` | — | — |
| 12 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 13 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 14 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bus_bookings`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Bus-leg booking details (trip, boarding/alighting stops, seat count, fare, check-in/boarding state).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_id` | `uuid` | NO | — | FK -> `bookings.id` | — |
| 3 | `scheduled_trip_id` | `uuid` | NO | — | FR -> `scheduled_trips.id` | Trip being booked (unconstrained in V2) |
| 4 | `boarding_stop_id` | `uuid` | YES | — | FR -> `master_route_stops.id` | Passenger boarding stop along the route |
| 5 | `alighting_stop_id` | `uuid` | YES | — | FR -> `master_route_stops.id` | Passenger alighting stop along the route |
| 6 | `number_of_seats` | `integer` | NO | — | — | — |
| 7 | `fare_per_seat` | `numeric(10,2)` | NO | — | — | — |
| 8 | `total_fare` | `numeric(10,2)` | NO | — | — | — |
| 9 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 10 | `checked_in_at` | `timestamptz` | YES | — | — | — |
| 11 | `checked_in_by_user_id` | `uuid` | YES | — | FR -> `users.id` | Conductor/staff user who checked in passenger |
| 12 | `boarded_at` | `timestamptz` | YES | — | — | — |
| 13 | `boarded_by_user_id` | `uuid` | YES | — | FR -> `users.id` | Conductor/driver user who scanned/boarded passenger |
| 14 | `completed_at` | `timestamptz` | YES | — | — | — |
| 15 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 16 | `cancellation_reason` | `text` | YES | — | — | — |
| 17 | `special_requests` | `text` | YES | — | — | — |
| 18 | `is_return` | `boolean` | NO | `false` | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_booking_driver_assignments`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Assigns a lounge transfer driver to pick up/drop off guests for a lounge booking.
- **Primary Key:** `id`
- **Schema Note:** Contains duplicate explicit FK definitions (`fk_driver` + `lounge_booking_driver_assignments_driver_id_fkey`, and `fk_lounge` + `lounge_booking_driver_assignments_lounge_id_fkey`).

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id`; FK -> `lounges.id` | — |
| 3 | `driver_id` | `uuid` | NO | — | FK -> `lounge_drivers.id`; FK -> `lounge_drivers.id` | — |
| 4 | `lounge_booking_id` | `uuid` | NO | — | FK -> `lounge_bookings.id` | — |
| 5 | `guest_name` | `varchar(255)` | NO | — | — | — |
| 6 | `guest_contact` | `varchar(20)` | NO | — | — | — |
| 7 | `driver_contact` | `varchar(20)` | NO | — | — | — |
| 8 | `status` | `varchar(50)` | NO | `'pending'::character varying` | — | — |
| 9 | `created_at` | `timestamp` | NO | `now()` | — | — |
| 10 | `updated_at` | `timestamp` | NO | `now()` | — | — |

#### Table: `lounge_booking_guests`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Guest roster and check-in/check-out timestamps for each lounge booking.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_booking_id` | `uuid` | NO | — | FK -> `lounge_bookings.id` | — |
| 3 | `guest_name` | `varchar(100)` | NO | — | — | — |
| 4 | `guest_phone` | `varchar(20)` | YES | — | — | — |
| 5 | `guest_nic` | `varchar(20)` | YES | — | — | — |
| 6 | `is_primary_guest` | `boolean` | YES | `false` | — | — |
| 7 | `checked_in` | `boolean` | YES | `false` | — | — |
| 8 | `checked_in_at` | `timestamptz` | YES | — | — | — |
| 9 | `checked_out` | `boolean` | YES | `false` | — | — |
| 10 | `checked_out_at` | `timestamptz` | YES | — | — | — |
| 11 | `special_requests` | `text` | YES | — | — | — |
| 12 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 13 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_booking_pre_orders`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Marketplace food/service items pre-ordered as part of a lounge booking.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_booking_id` | `uuid` | NO | — | FK -> `lounge_bookings.id` | — |
| 3 | `product_id` | `uuid` | YES | — | FR -> `lounge_products.id` | Marketplace product ordered (nullable for custom items) |
| 4 | `product_name` | `varchar(150)` | NO | — | — | — |
| 5 | `product_type` | `varchar(20)` | YES | — | — | — |
| 6 | `product_image_url` | `text` | YES | — | — | — |
| 7 | `quantity` | `integer` | NO | `1` | — | `((quantity > 0))` |
| 8 | `unit_price` | `numeric(10,2)` | YES | — | — | `((unit_price >= (0)::numeric))` |
| 9 | `total_price` | `numeric(10,2)` | YES | — | — | `((total_price >= (0)::numeric))` |
| 11 | `delivery_time` | `timestamptz` | YES | — | — | — |
| 12 | `status` | `lounge_booking_pre_order_status` (ENUM) | YES | `'pending'::lounge_booking_pre_order_status` | — | `(((status)::text = ANY (ARRAY[('pending'::character varying)::text, ('confirmed'::character varying)::text,...` |
| 13 | `prepared_at` | `timestamptz` | YES | — | — | — |
| 14 | `prepared_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 15 | `delivered_at` | `timestamptz` | YES | — | — | — |
| 16 | `delivered_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 17 | `notes` | `text` | YES | — | — | — |
| 18 | `staff_notes` | `text` | YES | — | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `delivery_preference` | `lounge_booking_delivery_preference` (ENUM) | NO | `'on_check_in'::lounge_booking_delivery_preference` | — | — |

#### Table: `lounge_bookings`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Lounge-leg reservations (scheduled/actual arrival, guests, pricing tier, QR code, and staff check-in/out).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_reference` | `varchar(255)` | YES | — | — | — |
| 3 | `user_id` | `uuid` | YES | — | FR -> `users.id` | Passenger user who owns the lounge booking |
| 4 | `lounge_id` | `uuid` | YES | — | FR -> `lounges.id` | Target lounge facility (unconstrained in V2) |
| 5 | `master_booking_id` | `uuid` | YES | — | FK -> `bookings.id` | — |
| 6 | `bus_booking_id` | `uuid` | YES | — | FK -> `bus_bookings.id` | — |
| 7 | `booking_type` | `varchar(50)` | NO | — | — | — |
| 8 | `scheduled_arrival` | `timestamptz` | NO | — | — | — |
| 9 | `scheduled_departure` | `timestamptz` | YES | — | — | — |
| 10 | `actual_arrival` | `timestamptz` | YES | — | — | — |
| 11 | `actual_departure` | `timestamptz` | YES | — | — | — |
| 12 | `number_of_guests` | `integer` | NO | — | — | — |
| 13 | `pricing_type` | `varchar(50)` | NO | — | — | — |
| 14 | `base_price` | `numeric(10,2)` | NO | `0.00` | — | — |
| 15 | `pre_order_total` | `numeric(10,2)` | NO | `0.00` | — | — |
| 16 | `discount_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 17 | `total_amount` | `numeric(10,2)` | NO | `0.00` | — | — |
| 18 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 19 | `payment_status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 20 | `primary_guest_name` | `varchar(255)` | NO | — | — | — |
| 21 | `primary_guest_phone` | `varchar(20)` | NO | — | — | — |
| 22 | `promo_code` | `varchar(50)` | YES | — | — | — |
| 23 | `special_requests` | `text` | YES | — | — | — |
| 24 | `internal_notes` | `text` | YES | — | — | — |
| 25 | `qr_code_data` | `varchar(255)` | YES | — | — | — |
| 26 | `qr_generated_at` | `timestamptz` | YES | — | — | — |
| 27 | `lounge_name` | `varchar(255)` | NO | — | — | — |
| 28 | `lounge_address` | `varchar(255)` | YES | — | — | — |
| 29 | `lounge_phone` | `varchar(20)` | YES | — | — | — |
| 30 | `price_per_guest` | `numeric(10,2)` | NO | `0.00` | — | — |
| 31 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 32 | `cancellation_reason` | `text` | YES | — | — | — |
| 33 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 34 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 35 | `checked_in_by_user_id` | `uuid` | YES | — | FR -> `users.id` | Lounge staff user who checked guest in |
| 36 | `checked_out_by_user_id` | `uuid` | YES | — | FR -> `users.id` | Lounge staff user who checked guest out |

#### Table: `lounge_capacity_holds`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Temporary guest slot holds preventing overbooking during an active checkout intent.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `intent_id` | `uuid` | NO | — | FK -> `booking_intents.id` | — |
| 4 | `date` | `date` | NO | — | — | — |
| 5 | `time_slot_start` | `time` | NO | — | — | — |
| 6 | `time_slot_end` | `time` | NO | — | — | `((time_slot_end <> time_slot_start))` |
| 7 | `guests_count` | `integer` | NO | `1` | — | `((guests_count > 0))` |
| 8 | `held_until` | `timestamptz` | NO | — | — | — |
| 9 | `status` | `varchar(20)` | YES | `'held'::character varying` | — | — |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `manual_booking_seats`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Seat-level records for phone/agent/walk-in manual bus bookings.
- **Primary Key:** `id`
- **Unique Constraints:** `(trip_seat_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `manual_booking_id` | `uuid` | NO | — | FK -> `manual_seat_bookings.id` | — |
| 3 | `trip_seat_id` | `uuid` | NO | — | UQ; FK -> `trip_seats.id` | — |
| 4 | `seat_number` | `varchar` | NO | — | — | — |
| 5 | `seat_price` | `numeric` | NO | — | — | `((seat_price >= (0)::numeric))` |
| 6 | `passenger_name` | `varchar` | YES | — | — | — |
| 7 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `manual_seat_bookings`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Conductor/agent/walk-in offline/manual bus bookings created outside the passenger app.
- **Primary Key:** `id`
- **Unique Constraints:** `(booking_reference)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_reference` | `varchar` | NO | — | UQ | — |
| 3 | `scheduled_trip_id` | `uuid` | NO | — | FK -> `scheduled_trips.id` | — |
| 4 | `created_by_user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 5 | `booking_type` | `varchar` | NO | — | — | `(((booking_type)::text = ANY ((ARRAY['phone'::character varying, 'agent'::character varying, 'walk_in'::cha...` |
| 6 | `passenger_name` | `varchar` | NO | — | — | — |
| 7 | `passenger_phone` | `varchar` | YES | — | — | — |
| 8 | `passenger_nic` | `varchar` | YES | — | — | — |
| 9 | `passenger_notes` | `text` | YES | — | — | — |
| 11 | `boarding_stop_id` | `uuid` | NO | — | FK -> `master_route_stops.id` | — |
| 13 | `alighting_stop_id` | `uuid` | NO | — | FK -> `master_route_stops.id` | — |
| 15 | `departure_datetime` | `timestamptz` | NO | — | — | — |
| 16 | `number_of_seats` | `integer` | NO | — | — | `((number_of_seats > 0))` |
| 17 | `total_fare` | `numeric` | NO | — | — | `((total_fare >= (0)::numeric))` |
| 18 | `payment_status` | `varchar` | NO | `'pending'::character varying` | — | `(((payment_status)::text = ANY ((ARRAY['pending'::character varying, 'partial'::character varying, 'paid'::...` |
| 19 | `amount_paid` | `numeric` | YES | `0` | — | `((amount_paid >= (0)::numeric))` |
| 20 | `payment_method` | `varchar` | YES | — | — | — |
| 21 | `payment_notes` | `text` | YES | — | — | — |
| 22 | `status` | `varchar` | NO | `'confirmed'::character varying` | — | `(((status)::text = ANY ((ARRAY['confirmed'::character varying, 'checked_in'::character varying, 'boarded'::...` |
| 23 | `confirmed_at` | `timestamptz` | YES | `now()` | — | — |
| 24 | `checked_in_at` | `timestamptz` | YES | — | — | — |
| 25 | `boarded_at` | `timestamptz` | YES | — | — | — |
| 26 | `completed_at` | `timestamptz` | YES | — | — | — |
| 27 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 28 | `cancellation_reason` | `text` | YES | — | — | — |
| 29 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 30 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `payment_attempts`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Tracks individual payment gateway initiation/resolution attempts per booking intent.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_intent_id` | `uuid` | NO | — | FK -> `booking_intents.id` | — |
| 3 | `payment_gateway` | `varchar(100)` | NO | — | — | — |
| 4 | `payment_reference` | `varchar(255)` | YES | — | — | — |
| 5 | `payment_uid` | `varchar(255)` | YES | — | — | — |
| 6 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | `(((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'success'::ch...` |
| 7 | `status_indicator` | `text` | YES | — | — | — |
| 8 | `initiated_at` | `timestamptz` | YES | `now()` | — | — |
| 9 | `resolved_at` | `timestamptz` | YES | — | — | — |

#### Table: `payment_audits`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Detailed raw request/response/webhook reconciliation audit trail for payment gateway events.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `intent_id` | `uuid` | YES | — | FK -> `booking_intents.id` | — |
| 3 | `payment_uid` | `varchar` | YES | — | — | — |
| 4 | `payment_reference` | `varchar` | YES | — | — | — |
| 5 | `event_type` | `payment_event_type` (ENUM) | NO | — | — | — |
| 6 | `event_source` | `payment_event_source` (ENUM) | NO | — | — | — |
| 7 | `expected_amount` | `numeric(12,2)` | YES | — | — | — |
| 8 | `received_amount` | `numeric(12,2)` | YES | — | — | — |
| 9 | `currency` | `varchar(10)` | YES | `'LKR'::character varying` | — | — |
| 10 | `amounts_match` | `boolean` | YES | — | — | — |
| 11 | `payment_status` | `varchar` | YES | — | — | — |
| 12 | `gateway_transaction_id` | `varchar` | YES | — | — | — |
| 13 | `request_payload` | `jsonb` | YES | — | — | — |
| 14 | `response_payload` | `jsonb` | YES | — | — | — |
| 15 | `raw_body` | `text` | YES | — | — | — |
| 16 | `http_status_code` | `integer` | YES | — | — | — |
| 17 | `http_method` | `varchar(10)` | YES | — | — | — |
| 18 | `endpoint_url` | `text` | YES | — | — | — |
| 19 | `error_message` | `text` | YES | — | — | — |
| 20 | `error_code` | `varchar(50)` | YES | — | — | — |
| 21 | `processing_time_ms` | `integer` | YES | — | — | — |
| 22 | `is_duplicate` | `boolean` | YES | `false` | — | — |
| 23 | `idempotency_key` | `varchar` | YES | — | — | — |
| 24 | `ip_address` | `varchar(45)` | YES | — | — | — |
| 25 | `user_agent` | `text` | YES | — | — | — |
| 26 | `correlation_id` | `varchar` | YES | — | — | — |
| 27 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 28 | `processed_at` | `timestamptz` | YES | — | — | — |

#### Table: `refunds`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Refund requests, 4-tier penalty calculations (system_cost), settlement clawback links, and admin approvals.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_id` | `uuid` | NO | — | FK -> `bookings.id` | — |
| 3 | `leg_id` | `uuid` | YES | — | FR -> `booking_intent_legs.id` | Specific itinerary leg being refunded (optional partial refund) |
| 4 | `transaction_id` | `uuid` | YES | — | FR -> `transactions.id` | Original payment transaction associated with the refund |
| 5 | `amount` | `numeric(10,2)` | NO | — | — | — |
| 6 | `reason` | `text` | NO | — | — | — |
| 7 | `refund_reference` | `varchar(100)` | YES | — | — | — |
| 8 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | `(((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'completed'::...` |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 10 | `refunded_at` | `timestamptz` | YES | — | — | — |
| 11 | `system_cost` | `numeric` | YES | `0` | — | — |
| 12 | `tier_applied` | `varchar(30)` | YES | `'tier_1'::character varying` | — | — |
| 13 | `processed_by_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |
| 14 | `admin_notes` | `text` | YES | — | — | — |

#### Table: `transactions`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Unified financial transaction log across bookings, lounge orders, transport services, and wallet top-ups.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FR -> `users.id` | User initiating the financial transaction |
| 3 | `reference_type` | `varchar(50)` | NO | — | — | `(((reference_type)::text = ANY (ARRAY[('booking'::character varying)::text, ('lounge_order'::character vary...` |
| 4 | `reference_id` | `uuid` | YES | — | FR -> `bookings.id / lounge_orders.id / transport_bookings.id / wallets_passenger.id` | Polymorphic entity UUID keyed by transactions.reference_type |
| 5 | `payment_source` | `varchar(50)` | NO | — | — | `(((payment_source)::text = ANY (ARRAY[('wallet'::character varying)::text, ('payhere'::character varying)::...` |
| 6 | `provider_reference` | `varchar(255)` | YES | — | — | — |
| 7 | `subtotal` | `numeric(12,2)` | NO | `0.00` | — | — |
| 8 | `tax_amount` | `numeric(12,2)` | NO | `0.00` | — | — |
| 9 | `total_amount` | `numeric(12,2)` | NO | — | — | — |
| 10 | `price_breakdown` | `jsonb` | YES | — | — | — |
| 11 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | `(((status)::text = ANY (ARRAY[('pending'::character varying)::text, ('success'::character varying)::text, (...` |
| 12 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 13 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `transport_bookings`
- **Domain:** 4. Unified Bookings & Payments
- **Purpose:** Last-mile pickup/drop vehicle bookings associated with a lounge stay or master booking.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_id` | `uuid` | YES | — | FK -> `bookings.id` | — |
| 3 | `user_id` | `uuid` | NO | — | FR -> `users.id` | Passenger requesting last-mile lounge transport |
| 4 | `lounge_id` | `uuid` | YES | — | FR -> `lounges.id` | Origin/destination lounge for transport |
| 5 | `pickup_location_id` | `uuid` | YES | — | FR -> `lounge_transport_locations.id` | Selected pickup/drop-off location |
| 6 | `vehicle_type` | `varchar(50)` | NO | — | — | — |
| 7 | `vehicle_quantity` | `integer` | NO | `1` | — | — |
| 8 | `transport_price` | `numeric(10,2)` | NO | `0.00` | — | — |
| 9 | `transport_date` | `date` | NO | — | — | — |
| 10 | `transport_time` | `time` | NO | — | — | — |
| 11 | `estimated_duration_minutes` | `integer` | YES | — | — | — |
| 12 | `booking_reference` | `varchar(255)` | NO | — | — | — |
| 13 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 14 | `payment_status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 15 | `payment_reference` | `varchar(255)` | YES | — | — | — |
| 16 | `driver_id` | `uuid` | YES | — | FR -> `lounge_drivers.id` | Assigned lounge transfer driver |
| 17 | `driver_assigned_at` | `timestamptz` | YES | — | — | — |
| 18 | `cancellation_reason` | `text` | YES | — | — | — |
| 19 | `refund_status` | `varchar(20)` | YES | — | — | — |
| 20 | `refund_amount` | `numeric(10,2)` | YES | — | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 23 | `lounge_transport_type` | `varchar(50)` | YES | — | — | — |

### 5. Lounges, Marketplace & Inventory

#### Table: `districts`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Master lookup list of Sri Lankan administrative districts.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `district` | `text` | NO | — | — | — |

#### Table: `lounge_drivers`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Registered shuttle/tuk-tuk/car drivers attached to a lounge for last-mile guest transfers.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `name` | `varchar(255)` | NO | — | — | — |
| 4 | `nic_number` | `varchar(20)` | NO | — | — | — |
| 5 | `contact_no` | `varchar(20)` | NO | — | — | — |
| 6 | `vehicle_no` | `varchar(20)` | NO | — | — | — |
| 7 | `vehicle_type` | `lounge_vehicle_type` (ENUM) | NO | — | — | — |
| 8 | `status` | `lounge_driver_status` (ENUM) | NO | `'active'::lounge_driver_status` | — | — |
| 9 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 10 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_inventory_discounts`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Product-level discount campaigns and percentage/fixed markdowns for lounge marketplace items.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_product_id` | `uuid` | NO | — | FK -> `lounge_products.id` | — |
| 3 | `discount_name` | `varchar(100)` | NO | — | — | — |
| 4 | `discount_type` | `varchar(20)` | NO | — | — | `((((discount_type)::text <> 'PERCENTAGE'::text) OR (discount_value <= (100)::numeric)))`; `(((discount_type)::text = ANY ((ARRAY['PERCENTAGE'::character varying, 'FIXED_AMOUNT'::character varying]):...` |
| 5 | `discount_value` | `numeric(12,2)` | NO | — | — | `((((discount_type)::text <> 'PERCENTAGE'::text) OR (discount_value <= (100)::numeric)))`; `((discount_value > (0)::numeric))` |
| 6 | `start_at` | `timestamptz` | NO | — | — | — |
| 7 | `end_at` | `timestamptz` | NO | — | — | `((end_at > start_at))` |
| 8 | `is_active` | `boolean` | NO | `true` | — | — |
| 9 | `created_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 10 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_inventory_items`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Admin-managed master catalog of standard inventory items available for lounges.
- **Primary Key:** `id`
- **Unique Constraints:** `(item_code)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `item_code` | `varchar(50)` | NO | — | UQ | — |
| 3 | `name` | `varchar(150)` | NO | — | — | — |
| 4 | `description` | `text` | YES | — | — | — |
| 5 | `category_id` | `uuid` | NO | — | FK -> `lounge_marketplace_categories.id` | — |
| 6 | `unit` | `varchar(50)` | NO | — | — | — |
| 7 | `image_url` | `text` | YES | — | — | — |
| 8 | `is_active` | `boolean` | NO | `true` | — | — |
| 9 | `created_by_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |
| 10 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_inventory_low_stock_alerts`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Automated stock-threshold alert records for lounge marketplace products.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_product_id` | `uuid` | NO | — | FK -> `lounge_products.id` | — |
| 3 | `current_stock` | `integer` | NO | — | — | `((current_stock >= 0))` |
| 4 | `reorder_level` | `integer` | NO | — | — | `((reorder_level >= 0))` |
| 5 | `recipient_phone` | `varchar(30)` | YES | — | — | — |
| 6 | `sms_message` | `text` | NO | — | — | — |
| 7 | `status` | `varchar(20)` | NO | `'PENDING'::character varying` | — | `(((status)::text = ANY ((ARRAY['PENDING'::character varying, 'PROCESSING'::character varying, 'SENT'::chara...` |
| 8 | `attempt_count` | `integer` | NO | `0` | — | `((attempt_count >= 0))` |
| 9 | `last_error` | `text` | YES | — | — | — |
| 10 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | NO | `now()` | — | — |
| 12 | `sent_at` | `timestamptz` | YES | — | — | — |
| 13 | `resolved_at` | `timestamptz` | YES | — | — | — |

#### Table: `lounge_inventory_transactions`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Inventory ledger tracking sales, stock-ins, and manual adjustments per lounge product.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `lounge_product_id` | `uuid` | NO | — | FK -> `lounge_products.id` | — |
| 4 | `transaction_type` | `varchar(20)` | NO | — | — | `(((transaction_type)::text = ANY ((ARRAY['SALE'::character varying, 'STOCK_IN'::character varying, 'ADJUSTM...` |
| 5 | `quantity` | `integer` | NO | — | — | `((quantity <> 0))` |
| 6 | `stock_before` | `integer` | NO | — | — | `((stock_before >= 0))` |
| 7 | `stock_after` | `integer` | NO | — | — | `((stock_after >= 0))` |
| 8 | `reference_id` | `varchar(100)` | YES | — | FR -> `lounge_orders.id / lounge_order_items.id` | Stored as varchar reference for stock movement source |
| 9 | `order_item_id` | `uuid` | YES | — | FK -> `lounge_order_items.id` | — |
| 10 | `reason` | `text` | YES | — | — | — |
| 11 | `created_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 12 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_marketplace_categories`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Hierarchical categories (parent/child) for lounge marketplace products and services.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `name` | `varchar(100)` | NO | — | — | — |
| 3 | `description` | `text` | YES | — | — | — |
| 4 | `icon_name` | `varchar(50)` | YES | — | — | — |
| 5 | `icon_url` | `text` | YES | — | — | — |
| 6 | `parent_category_id` | `uuid` | YES | — | FK -> `lounge_marketplace_categories.id` | — |
| 7 | `display_order` | `integer` | YES | `0` | — | — |
| 8 | `is_active` | `boolean` | YES | `true` | — | — |
| 9 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 10 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_order_items`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Line items, quantities, modifiers, and kitchen preparation statuses within a lounge order.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `order_id` | `uuid` | NO | — | FK -> `lounge_orders.id` | — |
| 3 | `product_id` | `uuid` | NO | — | FR -> `lounge_products.id` | Product ordered in line item |
| 4 | `product_name` | `varchar(150)` | NO | — | — | — |
| 5 | `product_type` | `varchar(20)` | NO | — | — | — |
| 6 | `product_image_url` | `text` | YES | — | — | — |
| 7 | `quantity` | `integer` | NO | `1` | — | `((quantity > 0))` |
| 8 | `unit_price` | `numeric(10,2)` | NO | — | — | `((unit_price >= (0)::numeric))` |
| 9 | `discount_amount` | `numeric(10,2)` | YES | `0` | — | `((discount_amount >= (0)::numeric))` |
| 10 | `total_price` | `numeric(10,2)` | NO | — | — | `((total_price >= (0)::numeric))` |
| 11 | `item_status` | `lounge_order_item_status` (ENUM) | YES | `'pending'::lounge_order_item_status` | — | `(((item_status)::text = ANY (ARRAY[('pending'::character varying)::text, ('confirmed'::character varying)::...` |
| 12 | `notes` | `text` | YES | — | — | — |
| 13 | `modifiers` | `jsonb` | YES | `'[]'::jsonb` | — | — |
| 14 | `started_preparing_at` | `timestamptz` | YES | — | — | — |
| 15 | `ready_at` | `timestamptz` | YES | — | — | — |
| 16 | `delivered_at` | `timestamptz` | YES | — | — | — |
| 17 | `prepared_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 18 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 19 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_orders`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Walk-in, table-service, or takeaway F&B/service orders placed inside a lounge.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `order_reference` | `varchar(30)` | NO | — | — | — |
| 3 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 4 | `user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 5 | `lounge_booking_id` | `uuid` | YES | — | FK -> `lounge_bookings.id` | — |
| 6 | `order_type` | `varchar(20)` | YES | `'in_lounge'::character varying` | — | `(((order_type)::text = ANY ((ARRAY['in_lounge'::character varying, 'table_service'::character varying, 'tak...` |
| 7 | `table_number` | `varchar(20)` | YES | — | — | — |
| 8 | `zone` | `varchar(50)` | YES | — | — | — |
| 9 | `subtotal` | `numeric(10,2)` | NO | — | — | `((subtotal >= (0)::numeric))` |
| 10 | `discount_amount` | `numeric(10,2)` | YES | `0` | — | `((discount_amount >= (0)::numeric))` |
| 11 | `tax_amount` | `numeric(10,2)` | YES | `0` | — | `((tax_amount >= (0)::numeric))` |
| 12 | `service_charge` | `numeric(10,2)` | YES | `0` | — | `((service_charge >= (0)::numeric))` |
| 13 | `total_amount` | `numeric(10,2)` | NO | — | — | `((total_amount >= (0)::numeric))` |
| 14 | `promotion_id` | `uuid` | YES | — | FK -> `lounge_promotions.id` | — |
| 15 | `promo_code` | `varchar(30)` | YES | — | — | — |
| 16 | `order_status` | `lounge_order_status` (ENUM) | NO | `'pending'::lounge_order_status` | — | `(((order_status)::text = ANY (ARRAY[('pending'::character varying)::text, ('confirmed'::character varying):...` |
| 17 | `payment_status` | `lounge_order_payment_status` (ENUM) | NO | `'pending'::lounge_order_payment_status` | — | `(((payment_status)::text = ANY (ARRAY[('pending'::character varying)::text, ('paid'::character varying)::te...` |
| 18 | `payment_method` | `varchar(30)` | YES | — | — | — |
| 19 | `payment_reference` | `varchar(100)` | YES | — | — | — |
| 20 | `paid_at` | `timestamptz` | YES | — | — | — |
| 21 | `taken_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 22 | `served_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 23 | `confirmed_at` | `timestamptz` | YES | — | — | — |
| 24 | `preparing_at` | `timestamptz` | YES | — | — | — |
| 25 | `ready_at` | `timestamptz` | YES | — | — | — |
| 26 | `served_at` | `timestamptz` | YES | — | — | — |
| 27 | `completed_at` | `timestamptz` | YES | — | — | — |
| 28 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 29 | `cancellation_reason` | `text` | YES | — | — | — |
| 30 | `cancelled_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 31 | `customer_name` | `varchar(100)` | YES | — | — | — |
| 32 | `customer_phone` | `varchar(20)` | YES | — | — | — |
| 33 | `special_instructions` | `text` | YES | — | — | — |
| 34 | `internal_notes` | `text` | YES | — | — | — |
| 35 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 36 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_owner_districts`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Junction table mapping lounge owners to districts where they operate.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `owner_id` | `uuid` | NO | `gen_random_uuid()` | FK -> `lounge_owners.id` | — |
| 3 | `district_id` | `uuid` | YES | — | FK -> `districts.id` | — |
| 4 | `owner_name` | `text` | YES | — | — | — |
| 5 | `business_name` | `text` | YES | — | — | — |

#### Table: `lounge_owners`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Lounge operator/business profiles, NIC/license verification state, and onboarding steps.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `business_name` | `varchar(255)` | YES | — | — | — |
| 4 | `business_license` | `varchar(100)` | YES | — | — | — |
| 5 | `manager_full_name` | `varchar(255)` | YES | — | — | — |
| 6 | `manager_nic_number` | `varchar(20)` | YES | — | — | — |
| 7 | `manager_email` | `varchar(255)` | YES | — | — | — |
| 10 | `registration_step` | `lounge_owner_registration_step` (ENUM) | YES | `'phone_verified'::lounge_owner_registration_step` | — | — |
| 11 | `profile_completed` | `boolean` | YES | `false` | — | — |
| 12 | `verification_status` | `lounge_owner_verification_status` (ENUM) | YES | `'pending'::lounge_owner_verification_status` | — | — |
| 13 | `verification_notes` | `text` | YES | — | — | — |
| 14 | `verified_at` | `timestamptz` | YES | — | — | — |
| 15 | `verified_by` | `uuid` | YES | — | FK -> `users.id` | — |
| 17 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 18 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `email` | `text` | YES | — | — | — |
| 21 | `contact_number` | `text` | YES | — | — | — |
| 22 | `nic` | `text` | YES | — | — | — |
| 23 | `district` | `varchar` | YES | — | — | — |
| 24 | `district_id` | `uuid` | YES | — | FK -> `districts.id` | — |

#### Table: `lounge_product_reviews`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Customer ratings, verified purchase reviews, and owner responses for lounge marketplace items.
- **Primary Key:** `id`
- **Unique Constraints:** `(product_id, user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `product_id` | `uuid` | NO | — | UQ(product_id,user_id); FK -> `lounge_products.id` | — |
| 3 | `user_id` | `uuid` | NO | — | UQ(product_id,user_id); FK -> `users.id` | — |
| 4 | `order_id` | `uuid` | YES | — | FK -> `lounge_orders.id` | — |
| 5 | `order_item_id` | `uuid` | YES | — | FK -> `lounge_order_items.id` | — |
| 6 | `rating` | `integer` | NO | — | — | `(((rating >= 1) AND (rating <= 5)))` |
| 7 | `title` | `varchar(100)` | YES | — | — | — |
| 8 | `comment` | `text` | YES | — | — | — |
| 9 | `images` | `text[]` | YES | — | — | — |
| 10 | `is_verified_purchase` | `boolean` | YES | `false` | — | — |
| 11 | `is_approved` | `boolean` | YES | `true` | — | — |
| 12 | `is_featured` | `boolean` | YES | `false` | — | — |
| 13 | `helpful_count` | `integer` | YES | `0` | — | — |
| 14 | `not_helpful_count` | `integer` | YES | `0` | — | — |
| 15 | `owner_response` | `text` | YES | — | — | — |
| 16 | `owner_response_at` | `timestamptz` | YES | — | — | — |
| 17 | `owner_response_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 18 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 19 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_products`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Lounge-specific marketplace catalog (food, services, combos) with pricing, stock, and availability windows.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `category_id` | `uuid` | NO | — | FK -> `lounge_marketplace_categories.id` | — |
| 4 | `name` | `varchar(150)` | NO | — | — | — |
| 5 | `description` | `text` | YES | — | — | — |
| 6 | `product_type` | `lounge_product_type` (ENUM) | NO | `'product'::lounge_product_type` | — | — |
| 7 | `price` | `numeric(10,2)` | NO | — | — | `((price >= (0)::numeric))` |
| 8 | `discounted_price` | `numeric(10,2)` | YES | — | — | `(((discounted_price IS NULL) OR (discounted_price < price)))`; `(((discounted_price IS NULL) OR (discounted_price >= (0)::numeric)))` |
| 9 | `image_url` | `text` | YES | — | — | — |
| 10 | `thumbnail_url` | `text` | YES | — | — | — |
| 11 | `stock_status` | `lounge_product_stock_status` (ENUM) | YES | `'in_stock'::lounge_product_stock_status` | — | `(((stock_status)::text = ANY (ARRAY[('in_stock'::character varying)::text, ('low_stock'::character varying)...` |
| 12 | `stock_quantity` | `integer` | YES | — | — | — |
| 13 | `is_available` | `boolean` | YES | `true` | — | — |
| 14 | `is_pre_orderable` | `boolean` | YES | `false` | — | — |
| 15 | `available_from` | `time` | YES | — | — | — |
| 16 | `available_until` | `time` | YES | — | — | — |
| 17 | `available_days` | `varchar[]` | YES | `ARRAY['mon'::text, 'tue'::text, 'wed'::text, 'thu'::text, 'fri'::text, 'sat'::text, 'sun'::text]` | — | — |
| 18 | `service_duration_minutes` | `integer` | YES | — | — | — |
| 19 | `is_vegetarian` | `boolean` | YES | `false` | — | — |
| 20 | `is_vegan` | `boolean` | YES | `false` | — | — |
| 21 | `is_halal` | `boolean` | YES | `false` | — | — |
| 22 | `allergens` | `text[]` | YES | — | — | — |
| 23 | `calories` | `integer` | YES | — | — | — |
| 24 | `display_order` | `integer` | YES | `0` | — | — |
| 25 | `is_featured` | `boolean` | YES | `false` | — | — |
| 26 | `tags` | `text[]` | YES | — | — | — |
| 27 | `average_rating` | `numeric(2,1)` | YES | `0.0` | — | `(((average_rating >= (0)::numeric) AND (average_rating <= (5)::numeric)))` |
| 28 | `total_reviews` | `integer` | YES | `0` | — | — |
| 29 | `is_active` | `boolean` | YES | `true` | — | — |
| 30 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 31 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 32 | `price_rate_type` | `rate_type` (ENUM) | YES | — | — | — |
| 33 | `inventory_item_id` | `uuid` | YES | — | FK -> `lounge_inventory_items.id` | — |
| 34 | `reorder_level` | `integer` | NO | `0` | — | `((reorder_level >= 0))` |

#### Table: `lounge_promotions`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Promo codes and discount rules configured per lounge for bookings or products.
- **Primary Key:** `id`
- **Unique Constraints:** `(lounge_id, promo_code)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | UQ(lounge_id,promo_code); FK -> `lounges.id` | — |
| 3 | `promo_code` | `varchar(30)` | NO | — | UQ(lounge_id,promo_code) | — |
| 4 | `name` | `varchar(100)` | NO | — | — | — |
| 5 | `description` | `text` | YES | — | — | — |
| 6 | `discount_type` | `varchar(20)` | NO | — | — | `(((discount_type)::text = ANY ((ARRAY['percentage'::character varying, 'fixed_amount'::character varying, '...` |
| 7 | `discount_value` | `numeric(10,2)` | NO | — | — | `((discount_value > (0)::numeric))` |
| 8 | `min_order_amount` | `numeric(10,2)` | YES | — | — | — |
| 9 | `max_discount_amount` | `numeric(10,2)` | YES | — | — | — |
| 10 | `applies_to` | `varchar(30)` | YES | `'all'::character varying` | — | `(((applies_to)::text = ANY ((ARRAY['all'::character varying, 'lounge_booking'::character varying, 'products...` |
| 11 | `applicable_product_ids` | `uuid[]` | YES | — | FR -> `lounge_products.id[]` | UUID array of scoped marketplace products |
| 12 | `applicable_category_ids` | `uuid[]` | YES | — | FR -> `lounge_marketplace_categories.id[]` | UUID array of scoped marketplace categories |
| 13 | `valid_from` | `timestamptz` | NO | — | — | — |
| 14 | `valid_until` | `timestamptz` | NO | — | — | `((valid_until > valid_from))` |
| 15 | `usage_limit` | `integer` | YES | — | — | — |
| 16 | `usage_count` | `integer` | YES | `0` | — | — |
| 17 | `usage_limit_per_user` | `integer` | YES | `1` | — | — |
| 18 | `first_time_users_only` | `boolean` | YES | `false` | — | — |
| 19 | `min_loyalty_points` | `integer` | YES | — | — | — |
| 20 | `is_active` | `boolean` | YES | `true` | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_routes`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Maps lounges to positions along master routes (between stop_before and stop_after).
- **Primary Key:** `id`
- **Unique Constraints:** `(lounge_id, master_route_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | UQ(lounge_id,master_route_id); FK -> `lounges.id` | — |
| 3 | `master_route_id` | `uuid` | NO | — | UQ(lounge_id,master_route_id); FK -> `master_routes.id` | — |
| 4 | `stop_before_id` | `uuid` | NO | — | FK -> `master_route_stops.id` | — |
| 5 | `stop_after_id` | `uuid` | NO | — | FK -> `master_route_stops.id` | — |
| 6 | `created_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |
| 7 | `updated_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `lounge_settings`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Global operational settings for lounges (e.g., transfer buffer minutes).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `buffer_minutes` | `integer` | NO | `15` | — | — |
| 3 | `description` | `text` | YES | — | — | — |
| 4 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 5 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `lounge_special_packages`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Curated bundled lounge packages (meals, transport, places) per lounge.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `package_name` | `text` | NO | — | — | — |
| 4 | `image_url` | `text` | YES | — | — | — |
| 5 | `package_type` | `text` | NO | — | — | `((package_type = ANY (ARRAY['platinum'::text, 'gold'::text, 'standard'::text])))` |
| 6 | `description` | `text` | NO | — | — | — |
| 7 | `price` | `numeric(10,2)` | NO | — | — | — |
| 8 | `is_active` | `boolean` | NO | `true` | — | — |
| 9 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 10 | `updated_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `pax` | `bigint` | YES | — | — | `((pax > 0))` |
| 12 | `transport_status` | `boolean` | YES | `false` | — | — |
| 13 | `transport_mode` | `transport_types` (ENUM) | YES | — | — | — |
| 15 | `meal-status` | `boolean` | YES | `false` | — | — |
| 16 | `breakfast-status` | `boolean` | YES | `false` | — | — |
| 17 | `breakfast-type` | `jsonb` | YES | — | — | — |
| 18 | `lunch-status` | `boolean` | YES | `false` | — | — |
| 19 | `lunch-type` | `jsonb` | YES | — | — | — |
| 20 | `evening-snack-status` | `boolean` | YES | `false` | — | — |
| 21 | `evening-snack-type` | `jsonb` | YES | — | — | — |
| 22 | `dinner-status` | `boolean` | YES | `false` | — | — |
| 23 | `dinner-type` | `jsonb` | YES | — | — | — |
| 24 | `places` | `jsonb` | YES | — | — | — |
| 25 | `transport-type` | `text` | YES | — | — | — |

#### Table: `lounge_staff`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Staff accounts employed at specific lounges with approval and employment statuses.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 5 | `full_name` | `varchar(255)` | YES | — | — | — |
| 6 | `nic_number` | `varchar(20)` | YES | — | — | — |
| 9 | `email` | `varchar(255)` | YES | — | — | — |
| 11 | `employment_status` | `lounge_staff_employment_status` (ENUM) | YES | `'active'::lounge_staff_employment_status` | — | `(((employment_status)::text = ANY (ARRAY[('active'::character varying)::text, ('terminated'::character vary...` |
| 12 | `hired_date` | `date` | YES | — | — | — |
| 13 | `terminated_date` | `date` | YES | — | — | — |
| 17 | `notes` | `text` | YES | — | — | — |
| 18 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 19 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `profile_completed` | `boolean` | YES | `false` | — | — |
| 21 | `approval_status` | `lounge_staff_approval_status` (ENUM) | NO | `'pending'::lounge_staff_approval_status` | — | — |

#### Table: `lounge_stop_metrics`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Historical dwell-time analytics (peak/off-peak/avg) for buses stopping at lounges along routes.
- **Primary Key:** `id`
- **Unique Constraints:** `(lounge_id, master_route_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | UQ(lounge_id,master_route_id); FK -> `lounges.id` | — |
| 3 | `master_route_id` | `uuid` | NO | — | UQ(lounge_id,master_route_id); FK -> `master_routes.id` | — |
| 4 | `average_dwell_time_minutes` | `numeric(6,2)` | NO | — | — | `((average_dwell_time_minutes >= (0)::numeric))` |
| 5 | `min_dwell_time_minutes` | `numeric(6,2)` | NO | — | — | `((min_dwell_time_minutes >= (0)::numeric))` |
| 6 | `max_dwell_time_minutes` | `numeric(6,2)` | NO | — | — | `((max_dwell_time_minutes >= min_dwell_time_minutes))` |
| 7 | `peak_hour_dwell_time_minutes` | `numeric(6,2)` | NO | — | — | `((peak_hour_dwell_time_minutes >= (0)::numeric))` |
| 8 | `off_peak_dwell_time_minutes` | `numeric(6,2)` | NO | — | — | `((off_peak_dwell_time_minutes >= (0)::numeric))` |
| 9 | `total_stops_recorded` | `integer` | NO | — | — | `((total_stops_recorded >= 0))` |
| 10 | `last_calculated_at` | `timestamptz` | YES | — | — | — |
| 11 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 12 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_transport_location_prices`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Vehicle-type fares (three-wheeler, car, van) for pickup/drop locations served by a lounge.
- **Primary Key:** `lounge_id`, `location_id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `lounge_id` | `uuid` | NO | — | PK; FK -> `lounges.id` | — |
| 2 | `location_id` | `uuid` | NO | — | PK; FK -> `lounge_transport_locations.id` | — |
| 3 | `three_wheeler_price` | `numeric(10,2)` | NO | `0` | — | `((three_wheeler_price >= (0)::numeric))` |
| 4 | `car_price` | `numeric(10,2)` | NO | `0` | — | `((car_price >= (0)::numeric))` |
| 5 | `van_price` | `numeric(10,2)` | NO | `0` | — | `((van_price >= (0)::numeric))` |
| 6 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_transport_locations`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Named last-mile pickup/drop-off geo-locations configured per lounge.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `lounge_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 3 | `location` | `varchar(255)` | NO | — | — | — |
| 4 | `latitude` | `double precision` | NO | — | — | — |
| 5 | `longitude` | `double precision` | NO | — | — | — |
| 6 | `status` | `lounge_location_status` (ENUM) | NO | `'active'::lounge_location_status` | — | — |
| 7 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 8 | `updated_at` | `timestamptz` | NO | `now()` | — | — |
| 9 | `est_duration` | `integer` | YES | — | — | `((est_duration > 0))` |
| 10 | `distance` | `double precision` | YES | — | — | `((distance > (0)::double precision))` |

#### Table: `lounges`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Core lounge facility profiles (location, pricing per 1h/2h/3h/until-bus, amenities, capacity, verification).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_owner_id` | `uuid` | NO | — | FK -> `lounge_owners.id` | — |
| 3 | `lounge_name` | `varchar(255)` | NO | — | — | — |
| 4 | `description` | `text` | YES | — | — | — |
| 5 | `address` | `text` | NO | — | — | — |
| 7 | `state` | `varchar(100)` | YES | `'Western'::character varying` | — | — |
| 8 | `country` | `varchar(100)` | YES | `'Sri Lanka'::character varying` | — | — |
| 9 | `postal_code` | `varchar(20)` | YES | — | — | — |
| 10 | `latitude` | `numeric(10,8)` | YES | — | — | — |
| 11 | `longitude` | `numeric(11,8)` | YES | — | — | — |
| 12 | `contact_phone` | `varchar(20)` | YES | — | — | — |
| 13 | `price_1_hour` | `numeric(10,2)` | YES | `NULL::numeric` | — | `(((price_1_hour IS NULL) OR (price_1_hour >= (0)::numeric)))` |
| 14 | `price_2_hours` | `numeric(10,2)` | YES | `NULL::numeric` | — | `(((price_2_hours IS NULL) OR (price_2_hours >= (0)::numeric)))` |
| 15 | `price_until_bus` | `numeric(10,2)` | YES | `NULL::numeric` | — | `(((price_until_bus IS NULL) OR (price_until_bus >= (0)::numeric)))` |
| 16 | `amenities` | `jsonb` | YES | `'[]'::jsonb` | — | — |
| 17 | `images` | `jsonb` | YES | `'[]'::jsonb` | — | — |
| 18 | `status` | `lounge_status` (ENUM) | YES | `'pending'::lounge_status` | — | — |
| 19 | `is_operational` | `boolean` | YES | `true` | — | — |
| 21 | `average_rating` | `numeric(3,2)` | YES | `0.00` | — | — |
| 23 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 24 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 25 | `capacity` | `integer` | YES | — | — | `((capacity > 0))` |
| 26 | `price_3_hours` | `numeric` | YES | — | — | `((price_3_hours >= (0)::numeric))` |
| 27 | `owner_id` | `uuid` | YES | — | FK -> `lounge_owners.id` | — |
| 28 | `marketplace_category_id` | `uuid` | YES | — | FK -> `lounge_marketplace_categories.id` | — |
| 29 | `verification_note` | `text` | YES | — | — | — |
| 30 | `total_staff` | `integer` | NO | `0` | — | — |
| 31 | `district` | `uuid` | YES | — | FK -> `districts.id` | — |

#### Table: `suggested_lounges`
- **Domain:** 5. Lounges, Marketplace & Inventory
- **Purpose:** Stores pre-computed pre-trip and post-trip lounge recommendations for legacy bookings.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `booking_id` | `uuid` | NO | — | FK -> `bookings_legacy.id` | — |
| 3 | `lounge_1_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 4 | `lounge_2_id` | `uuid` | NO | — | FK -> `lounges.id` | — |
| 5 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

### 6. Settlements, Wallets & Loyalty

#### Table: `company_wallet`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Singleton company treasury wallet holding platform commissions and the reserve threshold for payouts.
- **Primary Key:** `id`
- **Unique Constraints:** `(user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | UQ; FR -> `users.id` | Unique ledger owner placeholder UUID on singleton company_wallet (cloned from wallets_passenger) |
| 3 | `balance` | `numeric(12,2)` | YES | `0.00` | — | — |
| 4 | `status` | `varchar(20)` | YES | `'ACTIVE'::character varying` | — | — |
| 5 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 6 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 7 | `reserve_threshold` | `numeric` | NO | `50000` | — | — |

#### Table: `lounge_owner_bank_details`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Encrypted bank account details (AES IV + ciphertext) for lounge owners.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `bank_name` | `text` | NO | — | — | — |
| 3 | `branch_name` | `text` | NO | — | — | — |
| 4 | `branch_code` | `text` | NO | — | — | — |
| 5 | `ac_type` | `text` | NO | — | — | — |
| 6 | `ac_holder_name_encrypted` | `text` | NO | — | — | — |
| 7 | `ac_holder_name_iv` | `text` | NO | — | — | — |
| 8 | `ac_number_encrypted` | `text` | NO | — | — | — |
| 9 | `ac_number_iv` | `text` | NO | — | — | — |
| 10 | `swift_code_encrypted` | `text` | YES | — | — | — |
| 11 | `swift_code_iv` | `text` | YES | — | — | — |
| 12 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 13 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_owner_bank_links`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Associates a lounge owner and optional specific lounge to an encrypted bank detail record.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `owner_id` | `uuid` | NO | — | FK -> `lounge_owners.id` | — |
| 3 | `lounge_id` | `uuid` | YES | — | FK -> `lounges.id` | — |
| 4 | `bank_details_id` | `uuid` | NO | — | FK -> `lounge_owner_bank_details.id` | — |
| 5 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_owner_wallet_transactions`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Credit/debit transaction ledger for lounge owner wallets (settlements and withdrawals).
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `wallet_id` | `uuid` | NO | — | FK -> `lounge_owner_wallets.id` | — |
| 3 | `owner_id` | `uuid` | NO | — | FR -> `lounge_owners.id` | Denormalized lounge owner ID alongside wallet_id FK |
| 4 | `type` | `text` | NO | — | — | `((type = ANY (ARRAY['credit'::text, 'debit'::text])))` |
| 5 | `ref_type` | `text` | NO | — | — | `((ref_type = ANY (ARRAY['settlement'::text, 'withdrawal'::text])))` |
| 6 | `amount` | `numeric(14,2)` | NO | — | — | `((amount > (0)::numeric))` |
| 7 | `status` | `text` | NO | `'pending'::text` | — | `((status = ANY (ARRAY['pending'::text, 'completed'::text, 'failed'::text])))` |
| 8 | `description` | `text` | NO | `''::text` | — | — |
| 9 | `period_start` | `date` | YES | — | — | — |
| 10 | `period_end` | `date` | YES | — | — | — |
| 11 | `bank_details_id` | `uuid` | YES | — | FR -> `lounge_owner_bank_details.id` | Bank account used for withdrawal transaction |
| 12 | `admin_id` | `uuid` | YES | — | FR -> `admin_users.id` | Admin user who processed/approved withdrawal |
| 13 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 14 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_owner_wallets`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Wallet balances maintained for lounge owners.
- **Primary Key:** `id`
- **Unique Constraints:** `(owner_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `owner_id` | `uuid` | NO | — | UQ; FK -> `lounge_owners.id` | — |
| 3 | `balance` | `numeric(14,2)` | NO | `0` | — | `((balance >= (0)::numeric))` |
| 4 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 5 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `passenger_loyalty_ledger`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Audit ledger awarding loyalty points per confirmed passenger booking.
- **Primary Key:** `id`
- **Unique Constraints:** `(booking_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FR -> `users.id` | Passenger user receiving loyalty points |
| 3 | `booking_id` | `varchar(255)` | NO | — | UQ; FR -> `bookings.id` | Stored as varchar; unique per booking to ensure idempotency |
| 4 | `points` | `integer` | NO | — | — | — |
| 5 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `payout_frequency_requests`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Operator requests to switch payout cycle (e.g., 14-day to 7-day) with admin review status.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `payee_type` | `varchar(50)` | NO | `'bus_owner'::character varying` | — | — |
| 4 | `requested_frequency_days` | `integer` | NO | `7` | — | — |
| 5 | `reason` | `text` | NO | — | — | — |
| 6 | `status` | `varchar(20)` | NO | `'pending'::character varying` | — | — |
| 7 | `admin_notes` | `text` | YES | — | — | — |
| 8 | `reviewed_by` | `uuid` | YES | — | FK -> `users.id` | — |
| 9 | `reviewed_at` | `timestamptz` | YES | — | — | — |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `payout_tracker`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Tracks each payee's active payout cycle frequency (7/14 days), last payout date, and accumulated days.
- **Primary Key:** `id`
- **Unique Constraints:** `(payee_user_id, payee_type)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `payee_user_id` | `uuid` | NO | — | UQ(payee_user_id,payee_type); FK -> `users.id` | — |
| 3 | `payee_type` | `varchar` | NO | — | UQ(payee_user_id,payee_type) | `(((payee_type)::text = ANY ((ARRAY['bus_owner'::character varying, 'lounge_owner'::character varying, 'driv...` |
| 4 | `payout_frequency_days` | `integer` | NO | `14` | — | — |
| 5 | `last_payout_date` | `date` | YES | — | — | — |
| 6 | `next_payout_date` | `date` | YES | — | — | — |
| 7 | `days_accumulated` | `integer` | NO | `0` | — | — |
| 8 | `has_special_request` | `boolean` | NO | `false` | — | — |
| 9 | `special_request_date` | `timestamptz` | YES | — | — | — |
| 10 | `is_active` | `boolean` | NO | `true` | — | — |
| 11 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 12 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `settlement_batches`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Groups settled daily earnings for a payee into a completed or failed PayHere payout batch.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `payee_user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `payee_type` | `varchar` | NO | — | — | — |
| 4 | `period_start` | `date` | NO | — | — | — |
| 5 | `period_end` | `date` | NO | — | — | — |
| 6 | `total_days` | `integer` | NO | — | — | — |
| 7 | `total_settlements` | `integer` | NO | `0` | — | — |
| 8 | `total_gross_amount` | `numeric` | NO | `0` | — | — |
| 9 | `total_commission` | `numeric` | NO | `0` | — | — |
| 10 | `total_net_amount` | `numeric` | NO | `0` | — | — |
| 11 | `wallet_transaction_id` | `uuid` | YES | — | FR -> `wallet_transactions.id` | Debit ledger row created when PayHere batch payout completes |
| 12 | `status` | `varchar` | NO | `'processing'::character varying` | — | `(((status)::text = ANY ((ARRAY['processing'::character varying, 'completed'::character varying, 'failed'::c...` |
| 13 | `processed_at` | `timestamptz` | YES | `now()` | — | — |
| 14 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `settlement_config`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Dynamic key-value rules for default fares and revenue split percentages (bus/driver/conductor/lounge/company).
- **Primary Key:** `id`
- **Unique Constraints:** `(config_key)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `config_key` | `varchar` | NO | — | UQ | — |
| 3 | `config_value` | `numeric` | NO | — | — | — |
| 4 | `description` | `text` | YES | — | — | — |
| 5 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 6 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `settlements`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Per-booking/trip earning ledger rows (gross, commission, net) and refund clawbacks (is_deduction) per payee.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `payee_type` | `varchar` | NO | — | — | `(((payee_type)::text = ANY ((ARRAY['bus_owner'::character varying, 'lounge_owner'::character varying, 'driv...` |
| 3 | `payee_user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 4 | `booking_id` | `uuid` | YES | — | FK -> `bookings.id` | — |
| 5 | `booking_reference` | `varchar` | YES | — | — | — |
| 6 | `scheduled_trip_id` | `uuid` | YES | — | FR -> `scheduled_trips.id` | Bus trip associated with a bus_owner/driver/conductor settlement |
| 7 | `lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings.id` | Lounge booking associated with a lounge_owner settlement |
| 8 | `gross_amount` | `numeric` | NO | `0` | — | `((gross_amount >= (0)::numeric))` |
| 9 | `commission_rate` | `numeric` | NO | `0` | — | — |
| 10 | `commission_amount` | `numeric` | NO | `0` | — | `((commission_amount >= (0)::numeric))` |
| 11 | `net_amount` | `numeric` | NO | `0` | — | `((net_amount >= (0)::numeric))` |
| 12 | `currency` | `varchar` | YES | `'LKR'::character varying` | — | — |
| 13 | `earning_date` | `date` | NO | `CURRENT_DATE` | — | — |
| 14 | `status` | `varchar` | NO | `'pending'::character varying` | — | `(((status)::text = ANY ((ARRAY['pending'::character varying, 'accounted'::character varying, 'paid'::charac...` |
| 15 | `is_paid` | `boolean` | NO | `false` | — | — |
| 16 | `paid_at` | `timestamptz` | YES | — | — | — |
| 17 | `settlement_batch_id` | `uuid` | YES | — | FR -> `settlement_batches.id` | Batch ID assigned once grouped and paid |
| 18 | `notes` | `text` | YES | — | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 21 | `is_deduction` | `boolean` | NO | `false` | — | — |

#### Table: `wallet_transactions`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Immutable double-entry-style credit/debit ledger for company_wallet and user wallets including PayHere payout IDs.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `wallet_id` | `uuid` | NO | — | FR -> `company_wallet.id / users.wallet_id / wallets_passenger.id` | Target wallet UUID (company treasury or payee/passenger wallet) |
| 3 | `amount` | `numeric(12,2)` | NO | — | — | — |
| 4 | `transaction_type` | `varchar` | NO | — | — | `(((transaction_type)::text = ANY (ARRAY[('credit'::character varying)::text, ('debit'::character varying)::...` |
| 5 | `reference_type` | `varchar` | NO | — | — | `(((reference_type)::text = ANY (ARRAY[('settlement'::character varying)::text, ('withdrawal'::character var...` |
| 6 | `reference_id` | `uuid` | YES | — | FR -> `settlement_batches.id / bookings.id / lounge_bookings.id / refunds.id` | Polymorphic source entity keyed by wallet_transactions.reference_type |
| 7 | `gateway_reference` | `text` | YES | — | — | — |
| 8 | `description` | `text` | YES | — | — | — |
| 9 | `status` | `varchar` | NO | `'completed'::character varying` | — | `(((status)::text = ANY (ARRAY[('pending'::character varying)::text, ('completed'::character varying)::text,...` |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 11 | `balance_before` | `numeric` | NO | `0` | — | — |
| 12 | `balance_after` | `numeric` | NO | `0` | — | — |
| 13 | `payhere_payout_id` | `varchar` | YES | — | — | — |

#### Table: `wallets_passenger`
- **Domain:** 6. Settlements, Wallets & Loyalty
- **Purpose:** Digital e-wallet balances for passenger users.
- **Primary Key:** `id`
- **Unique Constraints:** `(user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | UQ; FR -> `users.id` | Passenger owning the e-wallet (UNIQUE) |
| 3 | `balance` | `numeric(12,2)` | YES | `0.00` | — | — |
| 4 | `status` | `varchar(20)` | YES | `'ACTIVE'::character varying` | — | — |
| 5 | `created_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |
| 6 | `updated_at` | `timestamptz` | YES | `CURRENT_TIMESTAMP` | — | — |

### 7. Passengers, Support & Road Reports

#### Table: `call_logs`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** In-app VoIP/Agora call session logs between drivers, conductors, and passengers on trips.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `trip_id` | `uuid` | NO | — | FR -> `scheduled_trips.id / active_trips.id` | Trip context for VoIP call |
| 3 | `caller_id` | `uuid` | NO | — | FR -> `users.id` | User initiating the in-app call |
| 4 | `receiver_id` | `uuid` | NO | — | FR -> `users.id` | User receiving the in-app call |
| 5 | `caller_role` | `varchar(20)` | NO | — | — | — |
| 6 | `receiver_role` | `varchar(20)` | NO | — | — | — |
| 7 | `channel_name` | `varchar(255)` | NO | — | — | — |
| 8 | `call_status` | `varchar(50)` | NO | `'initiated'::character varying` | — | — |
| 9 | `started_at` | `timestamptz` | YES | `now()` | — | — |
| 10 | `ended_at` | `timestamptz` | YES | — | — | — |
| 11 | `duration_seconds` | `integer` | YES | `0` | — | — |
| 12 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `complaint_escalation_history`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Immutable audit log of complaint escalation level transitions and admin reassignments.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `complaint_id` | `uuid` | NO | — | FK -> `report_issues.id` | — |
| 3 | `level` | `integer` | NO | — | — | — |
| 4 | `team_name` | `varchar` | NO | — | — | — |
| 5 | `escalated_at` | `timestamp` | NO | `now()` | — | — |
| 6 | `escalated_by` | `varchar` | NO | — | FR -> `admin_users.id / 'auto'` | Varchar holding admin UUID or literal 'auto' for SLA auto-escalation |
| 7 | `reason` | `text` | YES | — | — | — |
| 8 | `created_at` | `timestamp` | NO | `now()` | — | — |
| 9 | `from_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |
| 10 | `to_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |

#### Table: `complaint_escalations`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Current escalation state, assigned team, SLA due timestamp, and assigned admin per reported issue.
- **Primary Key:** `complaint_id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `complaint_id` | `uuid` | NO | — | PK; FK -> `report_issues.id` | — |
| 2 | `current_level` | `integer` | NO | `1` | — | — |
| 3 | `current_team` | `varchar` | NO | — | — | — |
| 4 | `assigned_to_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |
| 5 | `last_escalated_at` | `timestamp` | NO | `now()` | — | — |
| 6 | `next_escalation_due` | `timestamp` | YES | — | — | — |
| 7 | `created_at` | `timestamp` | NO | `now()` | — | — |
| 8 | `updated_at` | `timestamp` | NO | `now()` | — | — |
| 9 | `source_app` | `text` | YES | — | — | `((source_app = ANY (ARRAY['bus'::text, 'driver'::text, 'lounges'::text, 'passenger'::text])))` |
| 10 | `previous_assigned_admin_id` | `uuid` | YES | — | FK -> `admin_users.id` | — |

#### Table: `complaints`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** General user-submitted complaints table from mobile/web channels.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | YES | — | FR -> `users.id` | Complainant user ID |
| 3 | `user_role` | `varchar(50)` | NO | — | — | — |
| 4 | `name` | `varchar(255)` | NO | — | — | — |
| 5 | `contact` | `varchar(50)` | NO | — | — | — |
| 6 | `category` | `varchar(255)` | NO | — | — | — |
| 7 | `complaint_message` | `text` | NO | — | — | — |
| 8 | `photo_video` | `varchar(500)` | YES | `'Empty'::character varying` | — | — |
| 9 | `assigned_team` | `varchar(100)` | YES | — | — | — |
| 10 | `activity` | `text` | YES | — | — | — |
| 11 | `status` | `varchar(50)` | NO | `'Pending'::character varying` | — | — |
| 12 | `created_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `passengers`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Passenger profiles, KYC/verification details, emergency contacts, total trips, and loyalty point balances.
- **Primary Key:** `id`
- **Unique Constraints:** `(user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | UQ; FK -> `users.id` | — |
| 3 | `first_name` | `varchar(100)` | YES | — | — | — |
| 4 | `last_name` | `varchar(100)` | YES | — | — | — |
| 5 | `email` | `varchar(255)` | YES | — | — | — |
| 6 | `date_of_birth` | `date` | YES | — | — | — |
| 7 | `nic` | `varchar(50)` | YES | — | — | — |
| 8 | `address` | `text` | YES | — | — | — |
| 9 | `city` | `varchar(100)` | YES | — | — | — |
| 10 | `postal_code` | `varchar(20)` | YES | — | — | — |
| 11 | `profile_photo_url` | `text` | YES | — | — | — |
| 12 | `profile_completed` | `boolean` | NO | `false` | — | — |
| 13 | `emergency_contact_name` | `varchar(200)` | YES | — | — | — |
| 14 | `emergency_contact_phone` | `varchar(20)` | YES | — | — | — |
| 15 | `preferred_seat_type` | `varchar(50)` | YES | — | — | — |
| 16 | `special_requirements` | `text` | YES | — | — | — |
| 17 | `total_trips` | `integer` | NO | `0` | — | — |
| 18 | `loyalty_points` | `integer` | NO | `0` | — | — |
| 19 | `verification_status` | `varchar(20)` | NO | `'pending'::character varying` | — | `(((verification_status)::text = ANY ((ARRAY['pending'::character varying, 'verified'::character varying, 'r...` |
| 20 | `verification_notes` | `text` | YES | — | — | — |
| 21 | `verified_at` | `timestamptz` | YES | — | — | — |
| 22 | `verified_by` | `uuid` | YES | — | FK -> `users.id` | — |
| 23 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 24 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `rating_reviews_passenger`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Post-trip passenger ratings and quick tags for both bus journeys and lounge experiences.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `booking_id` | `uuid` | NO | — | FK -> `bookings_legacy.id` | — |
| 3 | `user_id` | `uuid` | NO | — | FR -> `users.id` | Passenger author of the rating/review |
| 4 | `lounge_id` | `uuid` | YES | — | FR -> `lounges.id` | Reviewed lounge facility when applicable |
| 5 | `booking_type` | `text` | NO | — | — | — |
| 6 | `bus_rating` | `integer` | YES | — | — | `(((bus_rating >= 1) AND (bus_rating <= 5)))` |
| 7 | `lounge_rating` | `integer` | YES | — | — | `(((lounge_rating >= 1) AND (lounge_rating <= 5)))` |
| 8 | `quick_tags` | `text[]` | YES | — | — | — |
| 9 | `comment` | `text` | YES | — | — | — |
| 10 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 12 | `average_rating` | `numeric(3,2)` | YES | — | — | — |

#### Table: `report_issues`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Driver/conductor/passenger incident and complaint reports linked to trips and escalation workflows.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `scheduled_trip_id` | `uuid` | YES | — | FK -> `scheduled_trips.id` | — |
| 3 | `active_trip_id` | `uuid` | YES | — | FK -> `active_trips.id` | — |
| 4 | `reported_by_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 5 | `issue_type` | `varchar(50)` | NO | — | — | `(((issue_type)::text = ANY ((ARRAY['bus_delay'::character varying, 'maintenance_issue'::character varying, ...` |
| 6 | `priority` | `varchar(20)` | NO | `'medium'::character varying` | — | `(((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character v...` |
| 7 | `status` | `varchar(20)` | NO | `'reported'::character varying` | — | `(((status)::text = ANY ((ARRAY['reported'::character varying, 'acknowledged'::character varying, 'in_progre...` |
| 8 | `description` | `text` | NO | — | — | — |
| 9 | `latitude` | `double precision` | YES | — | — | — |
| 10 | `longitude` | `double precision` | YES | — | — | — |
| 11 | `location_address` | `text` | YES | — | — | — |
| 12 | `image_url` | `text` | YES | — | — | — |
| 13 | `resolved_at` | `timestamp` | YES | — | — | — |
| 14 | `resolved_by_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 15 | `resolution_notes` | `text` | YES | — | — | — |
| 16 | `notified_passengers` | `boolean` | YES | `false` | — | — |
| 17 | `created_at` | `timestamp` | NO | `now()` | — | — |
| 18 | `updated_at` | `timestamp` | NO | `now()` | — | — |

#### Table: `road_report_votes`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Community upvote/downvote records on crowd-sourced road hazard reports.
- **Primary Key:** `id`
- **Unique Constraints:** `(report_id, user_id)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `report_id` | `uuid` | NO | — | UQ(report_id,user_id); FK -> `road_reports.id` | — |
| 3 | `user_id` | `uuid` | NO | — | UQ(report_id,user_id); FK -> `users.id` | — |
| 4 | `vote_type` | `varchar` | NO | — | — | `(((vote_type)::text = ANY ((ARRAY['upvote'::character varying, 'downvote'::character varying])::text[])))` |
| 5 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `road_reports`
- **Domain:** 7. Passengers, Support & Road Reports
- **Purpose:** Waze-style crowd-sourced road hazards (crashes, speed traps, construction) with auto-expiry.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `report_type` | `varchar` | NO | — | — | `(((report_type)::text = ANY ((ARRAY['crash'::character varying, 'speed_trap'::character varying, 'slowdown'...` |
| 3 | `latitude` | `numeric` | NO | — | — | — |
| 4 | `longitude` | `numeric` | NO | — | — | — |
| 5 | `location_description` | `text` | YES | — | — | — |
| 6 | `reported_by` | `uuid` | YES | — | FK -> `users.id` | — |
| 7 | `active_trip_id` | `uuid` | YES | — | FK -> `active_trips.id` | — |
| 8 | `status` | `varchar` | NO | `'active'::character varying` | — | `(((status)::text = ANY ((ARRAY['active'::character varying, 'resolved'::character varying, 'expired'::chara...` |
| 9 | `expires_at` | `timestamptz` | NO | `(now() + '02:00:00'::interval)` | — | — |
| 10 | `upvote_count` | `integer` | YES | `0` | — | `((upvote_count >= 0))` |
| 11 | `downvote_count` | `integer` | YES | `0` | — | `((downvote_count >= 0))` |
| 12 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 13 | `updated_at` | `timestamptz` | NO | `now()` | — | — |
| 14 | `resolved_at` | `timestamptz` | YES | — | — | — |

### 8. Advertising & Lounge Broadcasts

#### Table: `advertisement_calculation`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Lookup rates defining cost per playback second for each advertisement traffic level.
- **Primary Key:** `traffic_level`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `traffic_level` | `text` | NO | — | PK | — |
| 2 | `cost_per_second` | `numeric(12,4)` | NO | — | — | `((cost_per_second >= (0)::numeric))` |
| 3 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 4 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `advertisement_cost_aggregates`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Daily aggregated play counts, playback seconds, and billed costs per advertisement and traffic tier.
- **Primary Key:** `advertisement_id`, `traffic_level`, `cost_date`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `advertisement_id` | `text` | NO | — | PK; FR -> `advertisements.id` | Stored as text; logical reference to advertisements campaign ID |
| 2 | `advertisement_name` | `text` | NO | — | — | — |
| 3 | `traffic_level` | `text` | NO | — | PK; FK -> `advertisement_calculation.traffic_level` | — |
| 4 | `cost_date` | `date` | NO | — | PK | — |
| 5 | `play_count` | `integer` | NO | `0` | — | — |
| 6 | `total_seconds` | `integer` | NO | `0` | — | — |
| 7 | `total_cost` | `numeric(14,2)` | NO | `0` | — | — |
| 8 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `advertisement_groups`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Logical playlists/groups mapping advertisements to target lounges.
- **Primary Key:** `id`
- **Unique Constraints:** `(group_name)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `group_name` | `varchar(255)` | NO | — | UQ | — |
| 3 | `lounges` | `text` | YES | — | — | — |
| 4 | `no_of_advertisements` | `integer` | YES | `0` | — | — |
| 5 | `created_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |
| 6 | `updated_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |

#### Table: `advertisement_playback_logs`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Raw audit log of individual advertisement playback events on lounge TVs.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `bigint` | NO | `nextval('advertisement_playback_logs_id_seq'::regclass)` | PK | — |
| 2 | `advertisement_id` | `text` | NO | — | FR -> `advertisements.id` | Stored as text; logical reference to advertisements campaign ID |
| 3 | `advertisement_name` | `text` | NO | — | — | — |
| 4 | `traffic_level` | `text` | NO | — | FK -> `advertisement_calculation.traffic_level` | — |
| 5 | `duration_seconds` | `integer` | NO | — | — | `((duration_seconds > 0))` |
| 6 | `played_at` | `timestamptz` | NO | — | — | — |
| 7 | `created_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `advertisements`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Master campaign definitions, media URLs, targeting, priority, and recurrence schedules for lounge digital signage.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `advertisement_name` | `varchar(255)` | NO | — | — | — |
| 3 | `description` | `text` | YES | — | — | — |
| 4 | `advertisement_category` | `varchar(100)` | YES | — | — | `(((advertisement_category)::text = ANY ((ARRAY['internal branding'::character varying, 'commercial'::charac...` |
| 5 | `media_duration` | `integer` | YES | — | — | — |
| 6 | `media_url` | `text` | YES | — | — | — |
| 7 | `media_type` | `varchar(50)` | YES | — | — | `(((media_type)::text = ANY ((ARRAY['image'::character varying, 'video'::character varying, 'gif'::character...` |
| 8 | `lounge_group_name` | `varchar(255)` | YES | — | — | — |
| 9 | `priority` | `varchar(20)` | YES | — | — | `(((priority)::text = ANY ((ARRAY['high'::character varying, 'medium'::character varying, 'low'::character v...` |
| 10 | `version` | `integer` | YES | `1` | — | — |
| 11 | `schedule_type` | `varchar(50)` | YES | — | — | `(((schedule_type)::text = ANY ((ARRAY['recurring'::character varying, 'one-time'::character varying, 'on st...` |
| 12 | `frequency` | `varchar(50)` | YES | — | — | `(((frequency)::text = ANY ((ARRAY['daily'::character varying, 'weekly'::character varying, 'monthly'::chara...` |
| 13 | `recurrence_interval` | `integer` | YES | — | — | — |
| 14 | `occurs_once_at` | `timestamp` | YES | — | — | — |
| 15 | `occurs_every_interval` | `integer` | YES | — | — | — |
| 16 | `weekly_days` | `varchar(100)` | YES | — | — | — |
| 17 | `monthly_day_of_month` | `integer` | YES | — | — | `(((monthly_day_of_month >= 1) AND (monthly_day_of_month <= 31)))` |
| 18 | `monthly_week` | `varchar(20)` | YES | — | — | `(((monthly_week)::text = ANY ((ARRAY['first'::character varying, 'second'::character varying, 'third'::char...` |
| 19 | `monthly_day` | `varchar(20)` | YES | — | — | `(((monthly_day_of_month >= 1) AND (monthly_day_of_month <= 31)))` |
| 20 | `start_time` | `time` | YES | — | — | — |
| 21 | `end_time` | `time` | YES | — | — | — |
| 22 | `max_idle_loop_duration` | `integer` | YES | — | — | — |
| 23 | `status` | `varchar(20)` | YES | `'active'::character varying` | — | `(((status)::text = ANY ((ARRAY['active'::character varying, 'paused'::character varying])::text[])))` |
| 24 | `created_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |
| 25 | `updated_at` | `timestamp` | YES | `CURRENT_TIMESTAMP` | — | — |
| 26 | `start_date` | `date` | YES | — | — | — |
| 27 | `end_date` | `date` | YES | — | — | — |
| 28 | `play_time_slots` | `text[]` | NO | `'{}'::text[]` | — | — |
| 29 | `selected_time_slots` | `text` | YES | — | — | — |

#### Table: `broadcast_messages`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Emergency/promotional text ticker announcements displayed on lounge TV screens.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | — | PK | — |
| 2 | `message` | `text` | NO | — | — | — |
| 3 | `priority` | `text` | NO | `'normal'::text` | — | — |
| 4 | `display_duration_seconds` | `integer` | NO | — | — | `((display_duration_seconds > 0))` |
| 5 | `frequency_seconds` | `integer` | NO | — | — | `((frequency_seconds > 0))` |
| 6 | `start_at` | `timestamptz` | NO | `now()` | — | — |
| 7 | `end_at` | `timestamptz` | YES | — | — | — |
| 8 | `is_active` | `boolean` | NO | `true` | — | — |
| 9 | `show_on_lounge_tv` | `boolean` | NO | `true` | — | — |
| 10 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

#### Table: `lounge_ads`
- **Domain:** 8. Advertising & Lounge Broadcasts
- **Purpose:** Lounge-specific or global fallback TV advertisement media assets.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | — | PK | — |
| 2 | `lounge_id` | `uuid` | YES | — | FK -> `lounges.id` | — |
| 3 | `advertisement_name` | `text` | NO | — | — | — |
| 4 | `media_url` | `text` | NO | — | — | — |
| 5 | `media_type` | `text` | NO | — | — | — |
| 6 | `duration_seconds` | `integer` | NO | — | — | `((duration_seconds > 0))` |
| 7 | `priority` | `text` | NO | `'normal'::text` | — | — |
| 8 | `is_active` | `boolean` | NO | `true` | — | — |
| 9 | `is_default_for_all` | `boolean` | NO | `false` | — | — |
| 10 | `created_at` | `timestamptz` | NO | `now()` | — | — |
| 11 | `updated_at` | `timestamptz` | NO | `now()` | — | — |

### 9. Settings, Localization & Legacy

#### Table: `admin_notification_settings`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Stores admin SMS/mobile notification recipient arrays grouped by entity verification request type.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `lounge_owner_request_mobiles` | `text[]` | YES | `'{}'::text[]` | — | — |
| 3 | `lounge_request_mobiles` | `text[]` | YES | `'{}'::text[]` | — | — |
| 4 | `bus_owner_request_mobiles` | `text[]` | YES | `'{}'::text[]` | — | — |
| 5 | `driver_request_mobiles` | `text[]` | YES | `'{}'::text[]` | — | — |
| 6 | `conductor_request_mobiles` | `text[]` | YES | `'{}'::text[]` | — | — |
| 7 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 8 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `booking_intents_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 booking intent table with flat outbound/return JSON payloads.
- **Primary Key:** `id`
- **Unique Constraints:** `(idempotency_key)`; `(payment_reference)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 3 | `intent_type` | `varchar(50)` | NO | `'combined'::character varying` | — | — |
| 4 | `status` | `booking_intent_status` (ENUM) | NO | `'held'::booking_intent_status` | — | — |
| 5 | `bus_intent` | `jsonb` | YES | — | — | — |
| 6 | `pre_trip_lounge_intent` | `jsonb` | YES | — | — | — |
| 7 | `post_trip_lounge_intent` | `jsonb` | YES | — | — | — |
| 8 | `bus_fare` | `numeric(12,2)` | YES | `0` | — | — |
| 9 | `pre_lounge_fare` | `numeric(12,2)` | YES | `0` | — | — |
| 10 | `post_lounge_fare` | `numeric(12,2)` | YES | `0` | — | — |
| 11 | `total_amount` | `numeric(12,2)` | NO | — | — | — |
| 12 | `currency` | `varchar(3)` | YES | `'LKR'::character varying` | — | — |
| 13 | `pricing_snapshot` | `jsonb` | NO | `'{}'::jsonb` | — | — |
| 14 | `payment_reference` | `varchar(255)` | YES | — | UQ | — |
| 15 | `payment_status` | `intent_payment_status` (ENUM) | YES | — | — | — |
| 16 | `payment_gateway` | `varchar(50)` | YES | `'payable'::character varying` | — | — |
| 17 | `bus_booking_id` | `uuid` | YES | — | FR -> `bus_bookings_legacy.id` | Legacy outbound bus booking link |
| 18 | `pre_lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings_legacy.id` | Legacy pre-trip lounge booking link |
| 19 | `post_lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings_legacy.id` | Legacy post-trip lounge booking link |
| 20 | `expires_at` | `timestamptz` | NO | — | — | `((expires_at > created_at))` |
| 21 | `payment_initiated_at` | `timestamptz` | YES | — | — | — |
| 22 | `confirmed_at` | `timestamptz` | YES | — | — | — |
| 23 | `expired_at` | `timestamptz` | YES | — | — | — |
| 24 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 25 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 26 | `idempotency_key` | `varchar(255)` | YES | — | UQ | — |
| 27 | `payment_uid` | `varchar(255)` | YES | — | — | — |
| 28 | `payment_status_indicator` | `varchar(255)` | YES | — | — | — |
| 29 | `passenger_name` | `varchar(255)` | YES | — | — | — |
| 30 | `passenger_phone` | `varchar(50)` | YES | — | — | — |
| 31 | `transit_lounge_intent` | `jsonb` | YES | — | — | — |
| 32 | `transit_lounge_fare` | `numeric` | YES | `0` | — | — |
| 33 | `transit_lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings_legacy.id` | Legacy transit lounge booking link |
| 34 | `transport_intents` | `jsonb` | YES | — | — | — |
| 35 | `return_bus_intent` | `jsonb` | YES | — | — | — |
| 36 | `return_bus_booking_id` | `uuid` | YES | — | FK -> `bus_bookings_legacy.id` | — |
| 37 | `return_pre_trip_lounge_intent` | `jsonb` | YES | — | — | — |
| 38 | `return_post_trip_lounge_intent` | `jsonb` | YES | — | — | — |
| 39 | `return_pre_lounge_booking_id` | `uuid` | YES | — | FK -> `lounge_bookings_legacy.id` | — |
| 40 | `return_post_lounge_booking_id` | `uuid` | YES | — | FK -> `lounge_bookings_legacy.id` | — |
| 41 | `return_pre_lounge_fare` | `numeric` | YES | `0` | — | — |
| 42 | `return_post_lounge_fare` | `numeric` | YES | `0` | — | — |

#### Table: `bookings_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 master bookings table.
- **Primary Key:** `id`
- **Unique Constraints:** `(booking_reference)`; `(qr_code_data)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_reference` | `varchar` | NO | — | UQ | — |
| 3 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 4 | `booking_type` | `varchar` | NO | — | — | `(((booking_type)::text = ANY ((ARRAY['bus_only'::character varying, 'lounge_only'::character varying, 'bus_...` |
| 5 | `bus_total` | `numeric` | YES | `0` | — | `((bus_total >= (0)::numeric))` |
| 6 | `lounge_total` | `numeric` | YES | `0` | — | `((lounge_total >= (0)::numeric))` |
| 7 | `pre_order_total` | `numeric` | YES | `0` | — | `((pre_order_total >= (0)::numeric))` |
| 8 | `subtotal` | `numeric` | NO | — | — | `((subtotal >= (0)::numeric))` |
| 9 | `discount_amount` | `numeric` | YES | `0` | — | `((discount_amount >= (0)::numeric))` |
| 10 | `tax_amount` | `numeric` | YES | `0` | — | `((tax_amount >= (0)::numeric))` |
| 11 | `total_amount` | `numeric` | NO | — | — | `((total_amount >= (0)::numeric))` |
| 12 | `promo_code` | `varchar` | YES | — | — | — |
| 13 | `promo_discount_type` | `varchar` | YES | — | — | — |
| 14 | `promo_discount_value` | `numeric` | YES | `0` | — | — |
| 15 | `payment_status` | `varchar` | NO | `'pending'::character varying` | — | `(((payment_status)::text = ANY ((ARRAY['pending'::character varying, 'partial'::character varying, 'paid'::...` |
| 16 | `payment_method` | `varchar` | YES | — | — | — |
| 17 | `payment_reference` | `varchar` | YES | — | — | — |
| 18 | `payment_gateway` | `varchar` | YES | — | — | — |
| 19 | `paid_at` | `timestamptz` | YES | — | — | — |
| 20 | `booking_status` | `varchar` | NO | `'pending'::character varying` | — | `(((booking_status)::text = ANY ((ARRAY['pending'::character varying, 'confirmed'::character varying, 'in_pr...` |
| 21 | `passenger_name` | `varchar` | NO | — | — | — |
| 22 | `passenger_phone` | `varchar` | NO | — | — | — |
| 23 | `passenger_email` | `varchar` | YES | — | — | — |
| 24 | `confirmed_at` | `timestamptz` | YES | — | — | — |
| 25 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 26 | `cancellation_reason` | `text` | YES | — | — | — |
| 27 | `cancelled_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 28 | `completed_at` | `timestamptz` | YES | — | — | — |
| 29 | `refund_amount` | `numeric` | YES | `0` | — | `((refund_amount >= (0)::numeric))` |
| 30 | `refund_reference` | `varchar` | YES | — | — | — |
| 31 | `refunded_at` | `timestamptz` | YES | — | — | — |
| 32 | `booking_source` | `varchar` | YES | `'app'::character varying` | — | `(((booking_source)::text = ANY ((ARRAY['app'::character varying, 'web'::character varying, 'agent'::charact...` |
| 33 | `device_info` | `jsonb` | YES | — | — | — |
| 34 | `notes` | `text` | YES | — | — | — |
| 35 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 36 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 37 | `lounge_transport_total` | `numeric` | YES | `0` | — | `((lounge_transport_total >= (0)::numeric))` |
| 40 | `search_from_lounge` | `varchar` | YES | — | — | — |
| 41 | `search_to_lounge` | `varchar` | YES | — | — | — |
| 42 | `is_reviewed` | `boolean` | YES | `false` | — | — |
| 43 | `qr_code_data` | `varchar` | YES | — | UQ | — |
| 44 | `qr_generated_at` | `timestamptz` | YES | — | — | — |

#### Table: `bus_booking_seats_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 bus booking seat records.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `bus_booking_id` | `uuid` | NO | — | FK -> `bus_bookings_legacy.id` | — |
| 3 | `scheduled_trip_id` | `uuid` | NO | — | FK -> `scheduled_trips.id` | — |
| 4 | `trip_seat_id` | `uuid` | YES | — | FK -> `trip_seats.id` | — |
| 8 | `passenger_name` | `varchar` | NO | — | — | — |
| 9 | `passenger_phone` | `varchar` | YES | — | — | — |
| 10 | `passenger_email` | `varchar` | YES | — | — | — |
| 12 | `passenger_gender` | `varchar` | YES | — | — | `(((passenger_gender)::text = ANY ((ARRAY['male'::character varying, 'female'::character varying, 'other'::c...` |
| 13 | `passenger_nic` | `varchar` | YES | — | — | — |
| 14 | `is_primary_passenger` | `boolean` | YES | `false` | — | — |
| 15 | `status` | `varchar` | YES | `'booked'::character varying` | — | `(((status)::text = ANY ((ARRAY['pending'::character varying, 'booked'::character varying, 'checked_in'::cha...` |
| 18 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 19 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 20 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `bus_bookings_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 bus bookings table.
- **Primary Key:** `id`
- **Unique Constraints:** `(qr_code_data)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `booking_id` | `uuid` | NO | — | FK -> `bookings_legacy.id` | — |
| 3 | `scheduled_trip_id` | `uuid` | NO | — | FK -> `scheduled_trips.id` | — |
| 8 | `boarding_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 11 | `alighting_stop_id` | `uuid` | YES | — | FK -> `master_route_stops.id` | — |
| 18 | `number_of_seats` | `integer` | NO | — | — | `((number_of_seats > 0))` |
| 19 | `fare_per_seat` | `numeric` | NO | — | — | `((fare_per_seat >= (0)::numeric))` |
| 20 | `total_fare` | `numeric` | NO | — | — | `((total_fare >= (0)::numeric))` |
| 21 | `status` | `varchar` | NO | `'confirmed'::character varying` | — | `(((status)::text = ANY ((ARRAY['pending'::character varying, 'confirmed'::character varying, 'checked_in'::...` |
| 22 | `checked_in_at` | `timestamptz` | YES | — | — | — |
| 23 | `checked_in_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 24 | `boarded_at` | `timestamptz` | YES | — | — | — |
| 25 | `boarded_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 26 | `completed_at` | `timestamptz` | YES | — | — | — |
| 27 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 28 | `cancellation_reason` | `text` | YES | — | — | — |
| 29 | `qr_code_data` | `varchar` | YES | — | UQ | — |
| 30 | `qr_generated_at` | `timestamptz` | YES | — | — | — |
| 31 | `special_requests` | `text` | YES | — | — | — |
| 32 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 33 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 34 | `search_from_lounge` | `varchar` | YES | — | — | — |
| 35 | `search_to_lounge` | `varchar` | YES | — | — | — |
| 36 | `is_return` | `boolean` | YES | `false` | — | — |

#### Table: `lounge_booking_driver_assignments_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 driver assignment table.
- **Primary Key:** *None*

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | YES | — | — | — |
| 2 | `lounge_id` | `uuid` | YES | — | FR -> `lounges.id` | Legacy lounge reference |
| 3 | `driver_id` | `uuid` | YES | — | FR -> `lounge_drivers.id` | Legacy lounge driver reference |
| 4 | `lounge_booking_id` | `uuid` | YES | — | FR -> `lounge_bookings_legacy.id` | Legacy lounge booking reference |
| 5 | `guest_name` | `varchar(255)` | YES | — | — | — |
| 6 | `guest_contact` | `varchar(20)` | YES | — | — | — |
| 7 | `driver_contact` | `varchar(20)` | YES | — | — | — |
| 8 | `status` | `varchar(50)` | YES | — | — | — |
| 9 | `created_at` | `timestamp` | YES | — | — | — |
| 10 | `updated_at` | `timestamp` | YES | — | — | — |

#### Table: `lounge_bookings_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 lounge bookings table.
- **Primary Key:** `id`
- **Unique Constraints:** `(booking_reference)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `master_booking_id` | `uuid` | YES | — | FR -> `bookings_legacy.id` | Legacy parent booking reference |
| 3 | `lounge_id` | `uuid` | YES | — | FK -> `lounges.id` | — |
| 4 | `booking_type` | `text` | NO | — | — | — |
| 5 | `bus_booking_id` | `uuid` | YES | — | FK -> `bus_bookings_legacy.id` | — |
| 6 | `lounge_name` | `varchar(150)` | NO | `'Unknown Lounge'::character varying` | — | — |
| 7 | `lounge_address` | `text` | YES | — | — | — |
| 8 | `lounge_phone` | `varchar(20)` | YES | — | — | — |
| 9 | `scheduled_arrival` | `timestamptz` | NO | — | — | — |
| 10 | `scheduled_departure` | `timestamptz` | YES | — | — | — |
| 12 | `custom_duration_minutes` | `integer` | YES | — | — | — |
| 13 | `bus_departure_time` | `timestamptz` | YES | — | — | — |
| 14 | `bus_arrival_time` | `timestamptz` | YES | — | — | — |
| 15 | `number_of_guests` | `integer` | NO | `1` | — | `((number_of_guests > 0))` |
| 16 | `price_per_guest` | `numeric(10,2)` | YES | `0` | — | `((price_per_guest >= (0)::numeric))` |
| 17 | `total_amount` | `numeric(10,2)` | NO | — | — | `((total_amount >= (0)::numeric))` |
| 18 | `pre_order_total` | `numeric(10,2)` | YES | `0` | — | `((pre_order_total >= (0)::numeric))` |
| 19 | `status` | `lounge_booking_status` (ENUM) | NO | `'pending'::lounge_booking_status` | — | `(((status)::text = ANY (ARRAY[('pending'::character varying)::text, ('confirmed'::character varying)::text,...` |
| 20 | `actual_arrival` | `timestamptz` | YES | — | — | — |
| 21 | `actual_departure` | `timestamptz` | YES | — | — | — |
| 22 | `checked_in_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 23 | `checked_out_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 24 | `qr_code_data` | `varchar(100)` | YES | — | — | — |
| 25 | `qr_generated_at` | `timestamptz` | YES | — | — | — |
| 26 | `assigned_table` | `varchar(20)` | YES | — | — | — |
| 27 | `assigned_zone` | `varchar(50)` | YES | — | — | — |
| 28 | `selected_amenities` | `jsonb` | YES | `'[]'::jsonb` | — | — |
| 29 | `special_requests` | `text` | YES | — | — | — |
| 30 | `cancelled_at` | `timestamptz` | YES | — | — | — |
| 31 | `cancellation_reason` | `text` | YES | — | — | — |
| 32 | `cancelled_by_user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 33 | `reminder_sent_at` | `timestamptz` | YES | — | — | — |
| 34 | `bus_departure_alert_sent_at` | `timestamptz` | YES | — | — | — |
| 35 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 36 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 37 | `booking_reference` | `varchar(20)` | YES | — | UQ | — |
| 38 | `user_id` | `uuid` | YES | — | FK -> `users.id` | — |
| 39 | `base_price` | `numeric(10,2)` | YES | `0` | — | `((base_price >= (0)::numeric))` |
| 40 | `discount_amount` | `numeric(10,2)` | YES | `0` | — | `((discount_amount >= (0)::numeric))` |
| 41 | `payment_status` | `varchar(20)` | YES | `'pending'::character varying` | — | `(((payment_status)::text = ANY ((ARRAY['pending'::character varying, 'paid'::character varying, 'partial'::...` |
| 42 | `primary_guest_name` | `varchar(100)` | YES | `'Guest'::character varying` | — | — |
| 43 | `primary_guest_phone` | `varchar(20)` | YES | `''::character varying` | — | — |
| 44 | `promo_code` | `varchar(50)` | YES | — | — | — |
| 45 | `internal_notes` | `text` | YES | — | — | — |
| 47 | `pricing_type` | `text` | NO | — | — | — |

#### Table: `system_settings`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Global JSON/text configuration key-value pairs (e.g., admin notification preferences).
- **Primary Key:** `id`
- **Unique Constraints:** `(setting_key)`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `uuid_generate_v4()` | PK | — |
| 2 | `setting_key` | `varchar(100)` | NO | — | UQ | — |
| 3 | `setting_value` | `text` | NO | — | — | — |
| 4 | `description` | `text` | YES | — | — | — |
| 5 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 6 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `translations`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Multi-language dictionary mapping text keys to English, Sinhala, and Tamil translations.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `text` | NO | — | PK | — |
| 2 | `english_meaning` | `text` | NO | — | — | — |
| 3 | `sinhala_meaning` | `text` | NO | — | — | — |
| 4 | `tamil_meaning` | `text` | NO | — | — | — |
| 5 | `updated_at` | `timestamptz` | YES | `now()` | — | — |

#### Table: `transport_bookings_legacy`
- **Domain:** 9. Settings, Localization & Legacy
- **Purpose:** Archived V1 transport bookings table.
- **Primary Key:** `id`

| # | Column Name | Data Type | Nullable | Default | Key / Constraints | Notes |
| :---: | :--- | :--- | :---: | :--- | :--- | :--- |
| 1 | `id` | `uuid` | NO | `gen_random_uuid()` | PK | — |
| 2 | `booking_id` | `uuid` | YES | — | FK -> `bookings_legacy.id` | — |
| 3 | `user_id` | `uuid` | NO | — | FK -> `users.id` | — |
| 4 | `lounge_id` | `uuid` | YES | — | FK -> `lounges.id` | — |
| 5 | `pickup_location_id` | `uuid` | YES | — | FK -> `lounge_transport_locations.id` | — |
| 6 | `vehicle_type` | `varchar(50)` | NO | — | — | — |
| 7 | `vehicle_quantity` | `integer` | YES | `1` | — | — |
| 8 | `transport_price` | `numeric(10,2)` | NO | — | — | — |
| 9 | `transport_date` | `date` | NO | — | — | — |
| 10 | `transport_time` | `timestamptz` | NO | — | — | — |
| 11 | `estimated_duration_minutes` | `integer` | YES | — | — | — |
| 13 | `status` | `varchar(30)` | NO | `'pending'::character varying` | — | — |
| 14 | `payment_status` | `varchar(30)` | YES | `'pending'::character varying` | — | — |
| 18 | `cancellation_reason` | `text` | YES | — | — | — |
| 19 | `refund_status` | `varchar(30)` | YES | — | — | — |
| 20 | `refund_amount` | `numeric(10,2)` | YES | `0.00` | — | — |
| 21 | `created_at` | `timestamptz` | YES | `now()` | — | — |
| 22 | `updated_at` | `timestamptz` | YES | `now()` | — | — |
| 23 | `lounge_transport_type` | `varchar` | YES | — | — | — |

---

### 5.10 Database Views (5 Views)

#### View: `buses_with_total_seats`
- **Purpose:** Read-only view joining buses with their seat layout template to expose total_seats.

| # | Column Name | Data Type | Nullable |
| :---: | :--- | :--- | :---: |
| 1 | `id` | `uuid` | YES |
| 2 | `bus_owner_id` | `uuid` | YES |
| 3 | `permit_id` | `uuid` | YES |
| 4 | `bus_number` | `varchar(50)` | YES |
| 5 | `license_plate` | `varchar(20)` | YES |
| 6 | `bus_type` | `varchar(20)` | YES |
| 7 | `total_seats` | `integer` | YES |
| 8 | `manufacturing_year` | `integer` | YES |
| 9 | `last_maintenance_date` | `date` | YES |
| 10 | `insurance_expiry` | `date` | YES |
| 11 | `status` | `varchar(20)` | YES |
| 12 | `has_wifi` | `boolean` | YES |
| 13 | `has_ac` | `boolean` | YES |
| 14 | `has_charging_ports` | `boolean` | YES |
| 15 | `has_entertainment` | `boolean` | YES |
| 16 | `has_refreshments` | `boolean` | YES |
| 17 | `created_at` | `timestamp` | YES |
| 18 | `updated_at` | `timestamp` | YES |
| 19 | `seat_layout_id` | `uuid` | YES |

#### View: `v_complete_users`
- **Purpose:** Read-only view joining users with role-specific profile completeness details.

| # | Column Name | Data Type | Nullable |
| :---: | :--- | :--- | :---: |
| 1 | `id` | `uuid` | YES |
| 2 | `phone` | `varchar(15)` | YES |
| 3 | `email` | `varchar(255)` | YES |
| 4 | `first_name` | `varchar(100)` | YES |
| 5 | `last_name` | `varchar(100)` | YES |
| 6 | `roles` | `text[]` | YES |
| 7 | `profile_completed` | `boolean` | YES |
| 8 | `status` | `user_status` (ENUM) | YES |
| 9 | `phone_verified` | `boolean` | YES |
| 10 | `last_login_at` | `timestamptz` | YES |
| 11 | `created_at` | `timestamptz` | YES |

#### View: `v_pending_profiles`
- **Purpose:** Read-only view surfacing unverified or incomplete operator/staff/lounge owner profiles for admin review.

| # | Column Name | Data Type | Nullable |
| :---: | :--- | :--- | :---: |
| 1 | `id` | `uuid` | YES |
| 2 | `phone` | `varchar(15)` | YES |
| 3 | `email` | `varchar(255)` | YES |
| 4 | `first_name` | `varchar(100)` | YES |
| 5 | `last_name` | `varchar(100)` | YES |
| 6 | `profile_completed` | `boolean` | YES |
| 7 | `created_at` | `timestamptz` | YES |
| 8 | `hours_since_signup` | `numeric` | YES |

#### View: `v_route_stop_pairs`
- **Purpose:** Read-only view enumerating valid origin-destination stop pairs and distances along master routes.

| # | Column Name | Data Type | Nullable |
| :---: | :--- | :--- | :---: |
| 1 | `route_id` | `uuid` | YES |
| 2 | `route_number` | `varchar` | YES |
| 3 | `route_name` | `varchar` | YES |
| 4 | `origin_city` | `varchar` | YES |
| 5 | `destination_city` | `varchar` | YES |
| 6 | `from_stop_id` | `uuid` | YES |
| 7 | `from_stop_name` | `varchar` | YES |
| 8 | `from_order` | `integer` | YES |
| 9 | `to_stop_id` | `uuid` | YES |
| 10 | `to_stop_name` | `varchar` | YES |
| 11 | `to_order` | `integer` | YES |
| 12 | `stop_span` | `integer` | YES |

#### View: `v_unique_stops`
- **Purpose:** Read-only view of deduplicated stop names and coordinates across master_route_stops.

| # | Column Name | Data Type | Nullable |
| :---: | :--- | :--- | :---: |
| 1 | `id` | `uuid` | YES |
| 2 | `stop_name` | `varchar` | YES |
| 3 | `latitude` | `numeric(10,8)` | YES |
| 4 | `longitude` | `numeric(11,8)` | YES |
| 5 | `route_count` | `bigint` | YES |
| 6 | `routes` | `varchar[]` | YES |
