-- Special Assistance & Per-Trip Service Pricing Schema
-- Creates bus_service_pricing and bus_owner_pricing_agreements with strict FKs and partial unique index

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE IF NOT EXISTS public.bus_service_pricing (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    plan_code VARCHAR(50) NOT NULL,
    plan_name VARCHAR(100) NOT NULL,
    description TEXT,
    price_per_trip NUMERIC(12, 2) NOT NULL CHECK (price_per_trip >= 0),
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'retired')),
    created_by_admin_id UUID NOT NULL REFERENCES public.admin_users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_bus_service_pricing_plan_code UNIQUE (plan_code)
);

-- Forward migration cleanup if table was created with version / assistance_level / assistance_features
ALTER TABLE public.bus_service_pricing DROP CONSTRAINT IF EXISTS uq_bus_service_pricing_code_version;
ALTER TABLE public.bus_service_pricing DROP COLUMN IF EXISTS version;
ALTER TABLE public.bus_service_pricing DROP COLUMN IF EXISTS assistance_level;
ALTER TABLE public.bus_service_pricing DROP COLUMN IF EXISTS assistance_features;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'uq_bus_service_pricing_plan_code'
          AND conrelid = 'public.bus_service_pricing'::regclass
    ) THEN
        ALTER TABLE public.bus_service_pricing
            ADD CONSTRAINT uq_bus_service_pricing_plan_code UNIQUE (plan_code);
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_bsp_status ON public.bus_service_pricing(status);
CREATE INDEX IF NOT EXISTS idx_bsp_created_by_admin_id ON public.bus_service_pricing(created_by_admin_id);

CREATE TABLE IF NOT EXISTS public.bus_owner_pricing_agreements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    bus_owner_id UUID NOT NULL REFERENCES public.bus_owners(id) ON DELETE RESTRICT,
    pricing_id UUID NOT NULL REFERENCES public.bus_service_pricing(id) ON DELETE RESTRICT,
    accepted_by_user_id UUID REFERENCES public.users(id) ON DELETE RESTRICT,
    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'ended', 'cancelled')),
    accepted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    effective_from TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ended_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_bopa_effective_after_accepted CHECK (effective_from >= accepted_at),
    CONSTRAINT chk_bopa_ended_at_consistency CHECK (
        (status = 'active' AND ended_at IS NULL) OR
        (status IN ('ended', 'cancelled') AND ended_at IS NOT NULL)
    )
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_bopa_one_active_per_owner
    ON public.bus_owner_pricing_agreements(bus_owner_id)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_bopa_pricing_id ON public.bus_owner_pricing_agreements(pricing_id);
CREATE INDEX IF NOT EXISTS idx_bopa_bus_owner_id ON public.bus_owner_pricing_agreements(bus_owner_id);
