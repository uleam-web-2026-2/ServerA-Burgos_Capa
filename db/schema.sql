CREATE TABLE usuarios (
    id BIGSERIAL PRIMARY KEY,
    nombre TEXT,
    rol TEXT,
    clave_hash TEXT
);

CREATE UNIQUE INDEX idx_usuarios_nombre ON usuarios (nombre);

CREATE TABLE entrenadores (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    nombre TEXT NOT NULL,
    correo TEXT NOT NULL,
    usuario_id BIGINT,
    CONSTRAINT fk_entrenadores_usuario
        FOREIGN KEY (usuario_id) REFERENCES usuarios(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX idx_entrenadores_correo ON entrenadores (correo);
CREATE UNIQUE INDEX idx_entrenadores_usuario_id ON entrenadores (usuario_id);
CREATE INDEX idx_entrenadores_deleted_at ON entrenadores (deleted_at);

CREATE TABLE clientes (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    nombre TEXT NOT NULL,
    correo TEXT NOT NULL,
    objetivo TEXT NOT NULL,
    entrenador_id BIGINT NOT NULL REFERENCES entrenadores(id),
    usuario_id BIGINT,
    CONSTRAINT fk_clientes_usuario
        FOREIGN KEY (usuario_id) REFERENCES usuarios(id) ON DELETE SET NULL
);

CREATE UNIQUE INDEX idx_clientes_correo ON clientes (correo);
CREATE UNIQUE INDEX idx_clientes_usuario_id ON clientes (usuario_id);
CREATE INDEX idx_clientes_deleted_at ON clientes (deleted_at);

CREATE TABLE rutinas (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    titulo TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    dias_semana BIGINT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'pendiente',
    cliente_id BIGINT NOT NULL REFERENCES clientes(id)
);

CREATE INDEX idx_rutinas_deleted_at ON rutinas (deleted_at);

CREATE TABLE pagos (
    clave_idempotente VARCHAR(128) PRIMARY KEY,
    usuario_id BIGINT NOT NULL,
    monto_cents BIGINT NOT NULL,
    moneda VARCHAR(3) NOT NULL,
    descripcion TEXT NOT NULL,
    estado VARCHAR(20) NOT NULL DEFAULT 'pendiente',
    error VARCHAR(500),
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_pagos_usuario_id ON pagos (usuario_id);
CREATE INDEX idx_pagos_estado ON pagos (estado);
CREATE INDEX idx_pagos_deleted_at ON pagos (deleted_at);

CREATE TABLE cola_mensajes (
    id BIGSERIAL PRIMARY KEY,
    tipo VARCHAR(40) NOT NULL,
    clave_pago VARCHAR(128) NOT NULL,
    payload JSONB NOT NULL,
    intentos BIGINT NOT NULL DEFAULT 0,
    error VARCHAR(500),
    estado VARCHAR(20) NOT NULL DEFAULT 'pendiente',
    disponible_at TIMESTAMPTZ NOT NULL,
    procesado_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    CONSTRAINT uq_cola_tipo_clave UNIQUE (tipo, clave_pago)
);

CREATE INDEX idx_cola_mensajes_tipo ON cola_mensajes (tipo);
CREATE INDEX idx_cola_mensajes_estado ON cola_mensajes (estado);
