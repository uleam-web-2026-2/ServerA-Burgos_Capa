CREATE TABLE entrenadores (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    nombre TEXT NOT NULL,
    correo TEXT NOT NULL
);

CREATE UNIQUE INDEX idx_entrenadores_correo ON entrenadores (correo);
CREATE INDEX idx_entrenadores_deleted_at ON entrenadores (deleted_at);

CREATE TABLE clientes (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    nombre TEXT NOT NULL,
    correo TEXT NOT NULL,
    objetivo TEXT NOT NULL,
    entrenador_id BIGINT NOT NULL REFERENCES entrenadores(id)
);

CREATE UNIQUE INDEX idx_clientes_correo ON clientes (correo);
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

CREATE TABLE ejercicios (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    nombre TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    categoria TEXT NOT NULL,
    nivel TEXT NOT NULL DEFAULT 'principiante',
    CONSTRAINT chk_ejercicios_nivel CHECK (nivel IN ('principiante', 'intermedio', 'avanzado')),
    video_url TEXT,
    guia TEXT NOT NULL
);

CREATE INDEX idx_ejercicios_deleted_at ON ejercicios (deleted_at);

CREATE TABLE rutina_ejercicios (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    rutina_id BIGINT NOT NULL REFERENCES rutinas(id),
    ejercicio_id BIGINT NOT NULL REFERENCES ejercicios(id),
    dia BIGINT NOT NULL,
    series BIGINT NOT NULL,
    repeticiones BIGINT NOT NULL,
    rango_rpe TEXT NOT NULL,
    descanso_seg BIGINT NOT NULL,
    notas TEXT,
    CONSTRAINT chk_rutina_ejercicios_dia CHECK (dia BETWEEN 1 AND 7),
    CONSTRAINT chk_rutina_ejercicios_series CHECK (series > 0),
    CONSTRAINT chk_rutina_ejercicios_repeticiones CHECK (repeticiones > 0),
    CONSTRAINT chk_rutina_ejercicios_descanso_seg CHECK (descanso_seg >= 0)
);

CREATE UNIQUE INDEX idx_rutina_ejercicio_dia ON rutina_ejercicios (rutina_id, ejercicio_id, dia);
CREATE INDEX idx_rutina_ejercicios_deleted_at ON rutina_ejercicios (deleted_at);

CREATE TABLE resultados_entrenamiento (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    rutina_ejercicio_id BIGINT NOT NULL REFERENCES rutina_ejercicios(id),
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    series_completadas BIGINT NOT NULL,
    repeticiones BIGINT NOT NULL,
    peso_kg DOUBLE PRECISION NOT NULL,
    rpe BIGINT NOT NULL,
    sensacion TEXT,
    notas TEXT,
    CONSTRAINT chk_resultados_entrenamiento_series_completadas CHECK (series_completadas >= 0),
    CONSTRAINT chk_resultados_entrenamiento_repeticiones CHECK (repeticiones >= 0),
    CONSTRAINT chk_resultados_entrenamiento_peso_kg CHECK (peso_kg >= 0),
    CONSTRAINT chk_resultados_entrenamiento_rpe CHECK (rpe BETWEEN 1 AND 10)
);

CREATE INDEX idx_resultados_cliente ON resultados_entrenamiento (cliente_id, created_at);

CREATE TABLE usuarios (
    id BIGSERIAL PRIMARY KEY,
    nombre TEXT NOT NULL,
    rol TEXT NOT NULL,
    cliente_id BIGINT CONSTRAINT fk_usuarios_cliente REFERENCES clientes(id),
    entrenador_id BIGINT CONSTRAINT fk_usuarios_entrenador REFERENCES entrenadores(id),
    clave_hash TEXT NOT NULL,
    CONSTRAINT chk_usuarios_rol CHECK (rol IN ('cliente', 'entrenador')),
    CONSTRAINT ck_usuarios_perfil_rol CHECK (
        (cliente_id IS NULL OR rol = 'cliente')
        AND (entrenador_id IS NULL OR rol = 'entrenador')
    )
);

CREATE UNIQUE INDEX idx_usuarios_nombre ON usuarios (nombre);
CREATE INDEX idx_usuarios_cliente_id ON usuarios (cliente_id);
CREATE INDEX idx_usuarios_entrenador_id ON usuarios (entrenador_id);
