CREATE TABLE public.users (
	id bigserial NOT NULL,
	calimaco_id int8 NULL,
	alias varchar(200) NOT NULL,
	twofa_active bool DEFAULT false NULL,
	twofa_secret varchar(255) NULL,
	twofa_method varchar(50) NULL,
	status int2 DEFAULT 1 NULL,
	last_login_at timestamp NULL,
	created_at timestamp DEFAULT now() NULL,
	updated_at timestamp DEFAULT now() NULL,
	suggest_enable_twofa bool DEFAULT false NULL,
	CONSTRAINT users_alias_key UNIQUE (alias),
	CONSTRAINT users_calimaco_id_key UNIQUE (calimaco_id),
	CONSTRAINT users_pkey PRIMARY KEY (id)
);
 
-- public.challenges definition
 
CREATE TABLE public.challenges (
	id bigserial NOT NULL,
	user_id int8 NOT NULL,
	challenge_id varchar(100) NOT NULL,
	"type" varchar(50) NOT NULL,
	delivery_method varchar(50) NULL,
	delivery_destination varchar(200) NULL,
	otp_hash varchar(256) NULL,
	client_ip varchar(50) NULL,
	user_agent varchar(200) NULL,
	status int4 NOT NULL,
	expires_at timestamp NOT NULL,
	created_at timestamp DEFAULT now() NOT NULL,
	updated_at timestamp DEFAULT now() NOT NULL,
	CONSTRAINT challenges_pkey PRIMARY KEY (id)
);

