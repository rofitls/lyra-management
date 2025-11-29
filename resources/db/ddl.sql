CREATE TABLE tenants (
	id bigserial PRIMARY KEY,
	"name" varchar(255) NOT NULL,
	description text NULL,
	created_at timestamptz DEFAULT now() NULL,
	updated_at timestamptz DEFAULT now() NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	tenant_key varchar(255) NULL,
	CONSTRAINT tenants_name_key UNIQUE (name)
);

CREATE TABLE roles (
	id bigserial PRIMARY KEY,
	"name" varchar(255) NOT NULL,
	tenant_id BIGINT REFERENCES tenants(id) ON DELETE CASCADE,   
	role_type varchar(50) NOT NULL,
	created_at timestamptz DEFAULT now() NULL,
	updated_at timestamptz DEFAULT now() NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	is_active bool DEFAULT true NULL
);

CREATE TABLE users (
	id bigserial PRIMARY KEY,
	"name" varchar(255) NOT NULL,
	email varchar(255) NOT NULL,
	"password" varchar(255) NOT NULL,
	tenant_id BIGINT REFERENCES tenants(id) ON DELETE CASCADE,
	role_id BIGINT REFERENCES roles(id) ON DELETE CASCADE,
	created_at timestamptz DEFAULT now() NULL,
	updated_at timestamptz DEFAULT now() NULL,
	created_by int8 NULL,
	updated_by int8 NULL,
	is_active bool DEFAULT true NULL
);

CREATE TABLE heroes (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    subtitle TEXT,
    description TEXT,
    key_name VARCHAR(100) NOT NULL,
    is_multiple BOOLEAN DEFAULT TRUE,
    is_active bool default TRUE,
    is_deleted bool default FALSE,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE galleries (
    id BIGSERIAL PRIMARY KEY,
    galleryable_id BIGINT NOT NULL,
    galleryable_type VARCHAR(50) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    file_type VARCHAR(100) NOT NULL,
    title VARCHAR(255),
    description TEXT,
    is_used BOOLEAN DEFAULT TRUE,
    cta_text VARCHAR(255),
    cta_url VARCHAR(255),
    order_ INT DEFAULT 0,
    is_thumbnail BOOLEAN DEFAULT FALSE,
    is_logo BOOLEAN DEFAULT FALSE,
    is_active bool default TRUE,
    is_deleted bool default FALSE,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE footers (
    id BIGSERIAL PRIMARY KEY,
    credits TEXT,
    privacy_policy TEXT,
    contact TEXT, 
    email TEXT,
    sosmed1 TEXT,
    sosmed2 TEXT,
	sosmed3 TEXT,
	sosmed4 TEXT,
	sosmed5 TEXT,
	group_ TEXT,
	governance TEXT,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE news (
    id BIGSERIAL PRIMARY KEY,
    title_id VARCHAR(255),
    title_en VARCHAR(255),
    description_id TEXT,
    description_en TEXT,
	short_description_id TEXT,
    short_description_en TEXT,
	hashtag TEXT,
    slug VARCHAR(225),
    is_active BOOL default true,
    is_deleted BOOL default false,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE brands (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
    description_id TEXT,
    description_en TEXT,
	slug VARCHAR(225),
    is_active BOOL default true,
    is_deleted BOOL default false,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE categories (
    id BIGSERIAL PRIMARY KEY,
    name_id VARCHAR(255),
	name_en VARCHAR(255),
    is_active BOOL default true,
    is_deleted BOOL default false,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE products (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255),
	brand_id BIGINT REFERENCES brands(id) ON DELETE CASCADE,
	category_id BIGINT REFERENCES categories(id) ON DELETE CASCADE,   
	description_id TEXT,
	description_en TEXT,
	shopee_url TEXT,
	tokopedia_url TEXT,
    is_active BOOL default true,
    is_deleted BOOL default false,
    created_by BIGINT,
    updated_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);