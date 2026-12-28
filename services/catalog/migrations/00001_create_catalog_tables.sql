-- +goose Up

CREATE TABLE venues (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug TEXT NOT NULL,
    name JSONB NOT NULL,
    kind TEXT NOT NULL,
    logo_media_id UUID,
    cover_media_id UUID,
    theme_color TEXT,
    default_locale TEXT NOT NULL DEFAULT 'fa',
    enabled_locales TEXT[] NOT NULL DEFAULT '{fa}',
    status TEXT NOT NULL DEFAULT 'active',
    is_demo BOOLEAN NOT NULL DEFAULT FALSE,
    menu_version BIGINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT venues_slug_check
        CHECK (slug ~ '^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$'),

    CONSTRAINT venues_kind_check
        CHECK (kind IN ('cafe', 'restaurant')),

    CONSTRAINT venues_status_check
        CHECK (status IN ('pending', 'active', 'suspended')),

    CONSTRAINT venues_menu_version_check
        CHECK (menu_version >= 0),

    -- SPEC 7: fa is required in every multilingual text, so the venue
    -- name must be an object with a non-empty fa key. COALESCE matters:
    -- without fa the expression is NULL and a CHECK accepts NULL.
    CONSTRAINT venues_name_check
        CHECK (jsonb_typeof(name) = 'object'
               AND COALESCE(btrim(name->>'fa'), '') <> ''),

    -- W2-CORE-3: enabled_locales always contains fa, and default_locale
    -- must be one of the enabled locales.
    CONSTRAINT venues_locales_check
        CHECK ('fa' = ANY (enabled_locales)
               AND default_locale = ANY (enabled_locales)),

    -- Goes into the guest page CSS, so only #RRGGBB is accepted.
    CONSTRAINT venues_theme_color_check
        CHECK (theme_color ~ '^#[0-9A-Fa-f]{6}$')
);

CREATE UNIQUE INDEX idx_venues_slug ON venues (slug);


CREATE TABLE branches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL REFERENCES venues (id) ON DELETE CASCADE,
    -- name is TEXT, not JSONB: in release 1 the branch name is shown only
    -- in the owner panel, never to guests (docs/decisions/0016).
    name TEXT NOT NULL,
    address TEXT,
    phone TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_branches_venue_id ON branches (venue_id);

-- SPEC 7.2: release 1 creates exactly one default branch per venue.
CREATE UNIQUE INDEX idx_branches_one_default
    ON branches (venue_id)
    WHERE is_default;


-- Copied verbatim from libs/go/kit/README.md; the chassis reads and
-- writes these tables, so the DDL must match exactly.

CREATE TABLE outbox (
    event_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL,
    subject TEXT NOT NULL,
    payload JSONB NOT NULL,
    sent_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_outbox_venue_created_at
    ON outbox (venue_id, created_at);

CREATE INDEX idx_outbox_unsent
    ON outbox (created_at)
    WHERE sent_at IS NULL;

CREATE TABLE processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    venue_id UUID NOT NULL,
    user_id UUID,
    action TEXT NOT NULL,
    target TEXT NOT NULL,
    meta JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_log_venue_created_at
    ON audit_log (venue_id, created_at DESC);


-- +goose Down

DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS processed_events;
DROP TABLE IF EXISTS outbox;
DROP TABLE IF EXISTS branches;
DROP TABLE IF EXISTS venues;
