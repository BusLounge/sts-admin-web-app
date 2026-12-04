package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sts-backend/internal/models"
	"strings"

	"github.com/google/uuid"
)

type ServicePricingRepository struct {
	db *sql.DB
}

func NewServicePricingRepository(db *sql.DB) *ServicePricingRepository {
	return &ServicePricingRepository{db: db}
}

func normalizeFeatures(features []string) []string {
	seen := make(map[string]bool)
	cleaned := make([]string, 0, len(features))
	for _, f := range features {
		trimmed := strings.TrimSpace(f)
		if trimmed != "" && !seen[trimmed] {
			seen[trimmed] = true
			cleaned = append(cleaned, trimmed)
		}
	}
	return cleaned
}

func normalizeAssistanceLevel(level string) (string, error) {
	lvl := strings.ToLower(strings.TrimSpace(level))
	if lvl == "" {
		return "standard", nil
	}
	switch lvl {
	case "basic", "standard", "comprehensive":
		return lvl, nil
	default:
		return "", fmt.Errorf("invalid assistance_level '%s'; must be basic, standard, or comprehensive", level)
	}
}

func validatePricingPayload(planCode, planName string, price float64, assistanceLevel string, features []string) (string, string, float64, string, string, error) {
	code := strings.TrimSpace(planCode)
	name := strings.TrimSpace(planName)
	if code == "" || len(code) > 50 {
		return "", "", 0, "", "", fmt.Errorf("plan_code is required and must be at most 50 characters")
	}
	if name == "" || len(name) > 100 {
		return "", "", 0, "", "", fmt.Errorf("plan_name is required and must be at most 100 characters")
	}
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 || price > 9999999999.99 {
		return "", "", 0, "", "", fmt.Errorf("price_per_trip must be a valid non-negative LKR amount")
	}
	roundedPrice := math.Round(price*100) / 100

	lvl, err := normalizeAssistanceLevel(assistanceLevel)
	if err != nil {
		return "", "", 0, "", "", err
	}

	cleanedFeatures := normalizeFeatures(features)
	featuresJSON, err := json.Marshal(cleanedFeatures)
	if err != nil {
		return "", "", 0, "", "", fmt.Errorf("invalid assistance_features: %w", err)
	}

	return code, name, roundedPrice, lvl, string(featuresJSON), nil
}

// ListServicePricing lists all options for admins (optional status & search filter) with active owner counts.
func (r *ServicePricingRepository) ListServicePricing(statusFilter, search string) ([]models.BusServicePricing, error) {
	whereClauses := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	st := strings.ToLower(strings.TrimSpace(statusFilter))
	if st != "" && st != "all" {
		whereClauses = append(whereClauses, fmt.Sprintf("p.status = $%d", argIdx))
		args = append(args, st)
		argIdx++
	}

	q := strings.TrimSpace(search)
	if q != "" {
		whereClauses = append(whereClauses, fmt.Sprintf(
			"(p.plan_code ILIKE $%d OR p.plan_name ILIKE $%d OR COALESCE(p.description, '') ILIKE $%d)",
			argIdx, argIdx, argIdx,
		))
		args = append(args, "%"+q+"%")
		argIdx++
	}

	query := fmt.Sprintf(`
		SELECT
			p.id,
			p.plan_code,
			p.plan_name,
			p.description,
			p.price_per_trip,
			p.assistance_level,
			COALESCE(p.assistance_features, '[]'::jsonb),
			p.version,
			p.status,
			p.created_by_admin_id,
			COALESCE(au.full_name, au.email, '') AS created_by_admin_name,
			COUNT(a.id) FILTER (WHERE a.status = 'active') AS active_owners_count,
			p.created_at,
			p.updated_at
		FROM public.bus_service_pricing p
		LEFT JOIN public.admin_users au ON au.id = p.created_by_admin_id
		LEFT JOIN public.bus_owner_pricing_agreements a ON a.pricing_id = p.id AND a.status = 'active'
		WHERE %s
		GROUP BY p.id, au.full_name, au.email
		ORDER BY
			CASE p.status WHEN 'published' THEN 1 WHEN 'draft' THEN 2 ELSE 3 END,
			p.updated_at DESC
	`, strings.Join(whereClauses, " AND "))

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list bus service pricing: %w", err)
	}
	defer rows.Close()

	items := []models.BusServicePricing{}
	for rows.Next() {
		var item models.BusServicePricing
		var desc sql.NullString
		var featuresRaw []byte

		err := rows.Scan(
			&item.ID,
			&item.PlanCode,
			&item.PlanName,
			&desc,
			&item.PricePerTrip,
			&item.AssistanceLevel,
			&featuresRaw,
			&item.Version,
			&item.Status,
			&item.CreatedByAdminID,
			&item.CreatedByAdminName,
			&item.ActiveOwnersCount,
			&item.CreatedAt,
			&item.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan service pricing row: %w", err)
		}
		if desc.Valid {
			d := desc.String
			item.Description = &d
		}
		if err := json.Unmarshal(featuresRaw, &item.AssistanceFeatures); err != nil {
			item.AssistanceFeatures = []string{}
		}
		if item.AssistanceFeatures == nil {
			item.AssistanceFeatures = []string{}
		}
		items = append(items, item)
	}
	return items, nil
}

// GetServicePricingByID fetches one option by ID.
func (r *ServicePricingRepository) GetServicePricingByID(id uuid.UUID) (*models.BusServicePricing, error) {
	query := `
		SELECT
			p.id, p.plan_code, p.plan_name, p.description, p.price_per_trip,
			p.assistance_level, COALESCE(p.assistance_features, '[]'::jsonb),
			p.version, p.status, p.created_by_admin_id,
			COALESCE(au.full_name, au.email, '') AS created_by_admin_name,
			COUNT(a.id) FILTER (WHERE a.status = 'active') AS active_owners_count,
			p.created_at, p.updated_at
		FROM public.bus_service_pricing p
		LEFT JOIN public.admin_users au ON au.id = p.created_by_admin_id
		LEFT JOIN public.bus_owner_pricing_agreements a ON a.pricing_id = p.id AND a.status = 'active'
		WHERE p.id = $1
		GROUP BY p.id, au.full_name, au.email
	`
	var item models.BusServicePricing
	var desc sql.NullString
	var featuresRaw []byte

	err := r.db.QueryRow(query, id).Scan(
		&item.ID, &item.PlanCode, &item.PlanName, &desc, &item.PricePerTrip,
		&item.AssistanceLevel, &featuresRaw, &item.Version, &item.Status,
		&item.CreatedByAdminID, &item.CreatedByAdminName, &item.ActiveOwnersCount,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		d := desc.String
		item.Description = &d
	}
	if err := json.Unmarshal(featuresRaw, &item.AssistanceFeatures); err != nil {
		item.AssistanceFeatures = []string{}
	}
	return &item, nil
}

// CreateServicePricing creates a new option in bus_service_pricing.
func (r *ServicePricingRepository) CreateServicePricing(req models.CreateServicePricingRequest, adminID uuid.UUID) (*models.BusServicePricing, error) {
	code, name, price, lvl, featuresJSON, err := validatePricingPayload(
		req.PlanCode, req.PlanName, req.PricePerTrip, req.AssistanceLevel, req.AssistanceFeatures,
	)
	if err != nil {
		return nil, err
	}

	// Ensure created_by_admin_id exists in admin_users
	var exists bool
	if err := r.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM public.admin_users WHERE id = $1)`, adminID).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("authenticated admin user not found in admin_users")
	}

	status := "draft"
	if req.PublishImmediately {
		status = "published"
	}

	var descVal sql.NullString
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed != "" {
			descVal = sql.NullString{String: trimmed, Valid: true}
		}
	}

	// Calculate next version if same plan_code exists
	var maxVersion int
	_ = r.db.QueryRow(`SELECT COALESCE(MAX(version), 0) FROM public.bus_service_pricing WHERE LOWER(plan_code) = LOWER($1)`, code).Scan(&maxVersion)
	nextVersion := maxVersion + 1

	var newID uuid.UUID
	err = r.db.QueryRow(`
		INSERT INTO public.bus_service_pricing (
			plan_code, plan_name, description, price_per_trip,
			assistance_level, assistance_features, version, status, created_by_admin_id
		) VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9)
		RETURNING id
	`, code, name, descVal, price, lvl, featuresJSON, nextVersion, status, adminID).Scan(&newID)
	if err != nil {
		return nil, fmt.Errorf("failed to create service pricing option: %w", err)
	}

	return r.GetServicePricingByID(newID)
}

// UpdateServicePricing updates an option in place so subscribed bus owners immediately reflect updated fields.
func (r *ServicePricingRepository) UpdateServicePricing(id uuid.UUID, req models.UpdateServicePricingRequest) (*models.BusServicePricing, error) {
	code, name, price, lvl, featuresJSON, err := validatePricingPayload(
		req.PlanCode, req.PlanName, req.PricePerTrip, req.AssistanceLevel, req.AssistanceFeatures,
	)
	if err != nil {
		return nil, err
	}

	var descVal sql.NullString
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed != "" {
			descVal = sql.NullString{String: trimmed, Valid: true}
		}
	}

	res, err := r.db.Exec(`
		UPDATE public.bus_service_pricing
		SET plan_code = $1,
		    plan_name = $2,
		    description = $3,
		    price_per_trip = $4,
		    assistance_level = $5,
		    assistance_features = $6::jsonb,
		    updated_at = NOW()
		WHERE id = $7
	`, code, name, descVal, price, lvl, featuresJSON, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update service pricing option: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, sql.ErrNoRows
	}

	return r.GetServicePricingByID(id)
}

// UpdateServicePricingStatus sets status to 'published' or 'retired' (deactivated).
func (r *ServicePricingRepository) UpdateServicePricingStatus(id uuid.UUID, newStatus string) (*models.BusServicePricing, error) {
	if newStatus != "published" && newStatus != "retired" && newStatus != "draft" {
		return nil, fmt.Errorf("invalid target status '%s'", newStatus)
	}

	res, err := r.db.Exec(`
		UPDATE public.bus_service_pricing
		SET status = $1, updated_at = NOW()
		WHERE id = $2
	`, newStatus, id)
	if err != nil {
		return nil, fmt.Errorf("failed to update option status: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return nil, sql.ErrNoRows
	}

	return r.GetServicePricingByID(id)
}

// ListBusOwnerAgreements returns bus owners joined with their active (or historical) pricing agreement and pricing option.
func (r *ServicePricingRepository) ListBusOwnerAgreements(search, filterMode, pricingID string) ([]models.BusOwnerPricingAgreementView, error) {
	mode := strings.ToLower(strings.TrimSpace(filterMode))
	if mode == "" {
		mode = "all_owners"
	}

	args := []interface{}{}
	argIdx := 1
	whereClauses := []string{"1=1"}

	if q := strings.TrimSpace(search); q != "" {
		whereClauses = append(whereClauses, fmt.Sprintf(`(
			COALESCE(o.company_name, '') ILIKE $%d OR
			COALESCE(o.contact_person, '') ILIKE $%d OR
			COALESCE(o.business_email, '') ILIKE $%d OR
			COALESCE(o.business_phone, '') ILIKE $%d OR
			COALESCE(o.license_number, '') ILIKE $%d OR
			COALESCE(p.plan_name, '') ILIKE $%d OR
			COALESCE(p.plan_code, '') ILIKE $%d
		)`, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+q+"%")
		argIdx++
	}

	if pid := strings.TrimSpace(pricingID); pid != "" {
		parsedPID, err := uuid.Parse(pid)
		if err != nil {
			return nil, fmt.Errorf("invalid pricing_id filter")
		}
		whereClauses = append(whereClauses, fmt.Sprintf("a.pricing_id = $%d", argIdx))
		args = append(args, parsedPID)
		argIdx++
	}

	var query string
	if mode == "history" {
		query = fmt.Sprintf(`
			SELECT
				a.id AS agreement_id,
				o.id AS bus_owner_id,
				o.user_id,
				COALESCE(o.company_name, 'Unnamed Company'),
				COALESCE(o.contact_person, ''),
				COALESCE(o.business_email, ''),
				COALESCE(o.business_phone, ''),
				COALESCE(o.license_number, ''),
				o.verification_status::text,
				(SELECT COUNT(*) FROM public.buses b WHERE b.bus_owner_id = o.id) AS total_buses,
				p.id AS pricing_id,
				p.plan_code,
				p.plan_name,
				p.price_per_trip,
				p.assistance_level,
				COALESCE(p.assistance_features, '[]'::jsonb),
				p.status AS pricing_status,
				p.version AS pricing_version,
				a.status AS agreement_status,
				a.accepted_at,
				a.effective_from,
				a.ended_at
			FROM public.bus_owner_pricing_agreements a
			JOIN public.bus_owners o ON o.id = a.bus_owner_id
			JOIN public.bus_service_pricing p ON p.id = a.pricing_id
			WHERE %s
			ORDER BY a.accepted_at DESC
		`, strings.Join(whereClauses, " AND "))
	} else {
		switch mode {
		case "assigned":
			whereClauses = append(whereClauses, "a.id IS NOT NULL")
		case "unassigned":
			whereClauses = append(whereClauses, "a.id IS NULL")
		}

		query = fmt.Sprintf(`
			SELECT
				a.id AS agreement_id,
				o.id AS bus_owner_id,
				o.user_id,
				COALESCE(o.company_name, 'Unnamed Company'),
				COALESCE(o.contact_person, ''),
				COALESCE(o.business_email, ''),
				COALESCE(o.business_phone, ''),
				COALESCE(o.license_number, ''),
				o.verification_status::text,
				(SELECT COUNT(*) FROM public.buses b WHERE b.bus_owner_id = o.id) AS total_buses,
				p.id AS pricing_id,
				p.plan_code,
				p.plan_name,
				p.price_per_trip,
				p.assistance_level,
				COALESCE(p.assistance_features, '[]'::jsonb),
				p.status AS pricing_status,
				p.version AS pricing_version,
				COALESCE(a.status, 'not_selected') AS agreement_status,
				a.accepted_at,
				a.effective_from,
				a.ended_at
			FROM public.bus_owners o
			LEFT JOIN public.bus_owner_pricing_agreements a
				ON a.bus_owner_id = o.id AND a.status = 'active'
			LEFT JOIN public.bus_service_pricing p
				ON p.id = a.pricing_id
			WHERE %s
			ORDER BY (a.id IS NULL) ASC, a.accepted_at DESC NULLS LAST, o.company_name ASC
		`, strings.Join(whereClauses, " AND "))
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list bus owner pricing agreements: %w", err)
	}
	defer rows.Close()

	results := []models.BusOwnerPricingAgreementView{}
	for rows.Next() {
		var row models.BusOwnerPricingAgreementView
		var agID, uID, prID sql.NullString
		var pCode, pName, pLvl, pStatus sql.NullString
		var pPrice sql.NullFloat64
		var pVer sql.NullInt32
		var featuresRaw []byte
		var accAt, effFrom, endAt sql.NullTime

		err := rows.Scan(
			&agID, &row.BusOwnerID, &uID,
			&row.CompanyName, &row.ContactPerson, &row.BusinessEmail, &row.BusinessPhone,
			&row.LicenseNumber, &row.VerificationStatus, &row.TotalBuses,
			&prID, &pCode, &pName, &pPrice, &pLvl, &featuresRaw, &pStatus, &pVer,
			&row.AgreementStatus, &accAt, &effFrom, &endAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan bus owner agreement row: %w", err)
		}

		if agID.Valid {
			if parsed, err := uuid.Parse(agID.String); err == nil {
				row.AgreementID = &parsed
			}
		}
		if uID.Valid {
			if parsed, err := uuid.Parse(uID.String); err == nil {
				row.UserID = &parsed
			}
		}
		if prID.Valid {
			if parsed, err := uuid.Parse(prID.String); err == nil {
				row.PricingID = &parsed
			}
		}
		if pCode.Valid {
			v := pCode.String
			row.PlanCode = &v
		}
		if pName.Valid {
			v := pName.String
			row.PlanName = &v
		}
		if pPrice.Valid {
			v := pPrice.Float64
			row.PricePerTrip = &v
		}
		if pLvl.Valid {
			v := pLvl.String
			row.AssistanceLevel = &v
		}
		if pStatus.Valid {
			v := pStatus.String
			row.PricingStatus = &v
		}
		if pVer.Valid {
			v := int(pVer.Int32)
			row.PricingVersion = &v
		}
		if err := json.Unmarshal(featuresRaw, &row.AssistanceFeatures); err != nil {
			row.AssistanceFeatures = []string{}
		}
		if row.AssistanceFeatures == nil {
			row.AssistanceFeatures = []string{}
		}
		if accAt.Valid {
			t := accAt.Time
			row.AcceptedAt = &t
		}
		if effFrom.Valid {
			t := effFrom.Time
			row.EffectiveFrom = &t
		}
		if endAt.Valid {
			t := endAt.Time
			row.EndedAt = &t
		}

		results = append(results, row)
	}
	return results, nil
}

// AcceptServicePricing transactionally assigns a published pricing option to a bus owner,
// ending any prior active agreement in one atomic DB transaction.
func (r *ServicePricingRepository) AcceptServicePricing(busOwnerID, pricingID uuid.UUID, acceptedByUserID *uuid.UUID) (*models.BusOwnerPricingAgreementView, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// 1. Lock bus_owner row and resolve default user_id if omitted
	var ownerUserID sql.NullString
	err = tx.QueryRow(`SELECT user_id::text FROM public.bus_owners WHERE id = $1 FOR UPDATE`, busOwnerID).Scan(&ownerUserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("bus owner not found")
		}
		return nil, err
	}

	var actorUserID interface{} = nil
	if acceptedByUserID != nil && *acceptedByUserID != uuid.Nil {
		var exists bool
		_ = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM public.users WHERE id = $1)`, *acceptedByUserID).Scan(&exists)
		if !exists {
			return nil, fmt.Errorf("accepted_by_user_id does not exist in users")
		}
		actorUserID = *acceptedByUserID
	} else if ownerUserID.Valid && ownerUserID.String != "" {
		actorUserID = ownerUserID.String
	}

	// 2. Verify pricing record exists and is currently published
	var pricingStatus string
	err = tx.QueryRow(`SELECT status FROM public.bus_service_pricing WHERE id = $1 FOR UPDATE`, pricingID).Scan(&pricingStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("pricing option not found")
		}
		return nil, err
	}
	if pricingStatus != "published" {
		return nil, fmt.Errorf("pricing option is '%s'; only published options can be accepted", pricingStatus)
	}

	// 3. End any previous active agreement for this bus owner
	_, err = tx.Exec(`
		UPDATE public.bus_owner_pricing_agreements
		SET status = 'ended', ended_at = NOW(), updated_at = NOW()
		WHERE bus_owner_id = $1 AND status = 'active'
	`, busOwnerID)
	if err != nil {
		return nil, fmt.Errorf("failed to end previous active agreement: %w", err)
	}

	// 4. Insert new active agreement
	_, err = tx.Exec(`
		INSERT INTO public.bus_owner_pricing_agreements (
			bus_owner_id, pricing_id, accepted_by_user_id, status, accepted_at, effective_from
		) VALUES ($1, $2, $3, 'active', NOW(), NOW())
	`, busOwnerID, pricingID, actorUserID)
	if err != nil {
		return nil, fmt.Errorf("failed to create new pricing agreement: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	rows, err := r.ListBusOwnerAgreements("", "assigned", pricingID.String())
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.BusOwnerID == busOwnerID {
			return &row, nil
		}
	}
	return nil, nil
}
