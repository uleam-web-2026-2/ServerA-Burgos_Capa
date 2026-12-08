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
    modalidad_entrenamiento TEXT NOT NULL DEFAULT 'guiado'
        CHECK (modalidad_entrenamiento IN ('guiado', 'autonomo')),
    entrenador_id BIGINT NOT NULL REFERENCES entrenadores(id)
);

CREATE UNIQUE INDEX idx_clientes_correo ON clientes (correo);
CREATE INDEX idx_clientes_deleted_at ON clientes (deleted_at);

CREATE TABLE rutinas (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    entrenador_autor_id BIGINT REFERENCES entrenadores(id),
    titulo TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    dias_semana BIGINT NOT NULL,
    estado TEXT NOT NULL DEFAULT 'pendiente',
    cliente_id BIGINT NOT NULL REFERENCES clientes(id)
);

CREATE INDEX idx_rutinas_deleted_at ON rutinas (deleted_at);
CREATE INDEX idx_rutinas_entrenador_autor_id ON rutinas (entrenador_autor_id);

CREATE TABLE ejercicios (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_propietario_id BIGINT REFERENCES clientes(id),
    nombre TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    equipo VARCHAR(160),
    categoria TEXT NOT NULL,
    nivel TEXT NOT NULL DEFAULT 'principiante',
    CONSTRAINT chk_ejercicios_nivel CHECK (nivel IN ('principiante', 'intermedio', 'avanzado')),
    video_url TEXT,
    guia TEXT NOT NULL,
    fuente TEXT,
    fuente_id TEXT,
    licencia TEXT,
    autor_fuente TEXT,
    url_licencia TEXT,
    url_fuente TEXT
);

CREATE INDEX idx_ejercicios_deleted_at ON ejercicios (deleted_at);
CREATE INDEX idx_ejercicios_cliente_propietario_id ON ejercicios (cliente_propietario_id);
CREATE UNIQUE INDEX idx_ejercicios_fuente_id ON ejercicios (fuente, fuente_id);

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

CREATE TABLE plantillas_rutina (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    entrenador_id BIGINT NOT NULL REFERENCES entrenadores(id),
    titulo TEXT NOT NULL,
    descripcion TEXT NOT NULL,
    dias_semana BIGINT NOT NULL CHECK (dias_semana BETWEEN 1 AND 7)
);

CREATE INDEX idx_plantillas_rutina_entrenador_id ON plantillas_rutina (entrenador_id);
CREATE INDEX idx_plantillas_rutina_deleted_at ON plantillas_rutina (deleted_at);

CREATE TABLE plantillas_rutina_ejercicios (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    plantilla_id BIGINT NOT NULL REFERENCES plantillas_rutina(id),
    ejercicio_id BIGINT NOT NULL REFERENCES ejercicios(id),
    dia BIGINT NOT NULL CHECK (dia BETWEEN 1 AND 7),
    series BIGINT NOT NULL CHECK (series > 0),
    repeticiones BIGINT NOT NULL CHECK (repeticiones > 0),
    rango_rpe TEXT NOT NULL,
    descanso_seg BIGINT NOT NULL CHECK (descanso_seg >= 0),
    notas TEXT
);

CREATE UNIQUE INDEX idx_plantilla_ejercicio_dia ON plantillas_rutina_ejercicios (plantilla_id, ejercicio_id, dia);
CREATE INDEX idx_plantillas_rutina_ejercicios_deleted_at ON plantillas_rutina_ejercicios (deleted_at);

CREATE TABLE resultados_entrenamiento (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    rutina_ejercicio_id BIGINT NOT NULL REFERENCES rutina_ejercicios(id),
    ejercicio_realizado_id BIGINT REFERENCES ejercicios(id),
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
CREATE INDEX idx_resultados_entrenamiento_ejercicio_realizado_id ON resultados_entrenamiento (ejercicio_realizado_id);

CREATE TABLE perfiles_bienestar (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_id BIGINT NOT NULL UNIQUE REFERENCES clientes(id),
    modalidad_entrenamiento TEXT NOT NULL DEFAULT 'guiado'
        CHECK (modalidad_entrenamiento IN ('guiado', 'autonomo')),
    entrenador_id BIGINT REFERENCES entrenadores(id),
    estatura_cm DOUBLE PRECISION NOT NULL CHECK (estatura_cm > 0 AND estatura_cm <= 250),
    objetivo VARCHAR(300) NOT NULL,
    compartir_entrenador BOOLEAN NOT NULL DEFAULT FALSE,
    consentimiento_compartir_en TIMESTAMPTZ
);

CREATE INDEX idx_perfiles_bienestar_deleted_at ON perfiles_bienestar (deleted_at);

CREATE TABLE mediciones_corporales (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    peso_kg DOUBLE PRECISION NOT NULL CHECK (peso_kg > 0 AND peso_kg <= 500),
    grasa_corporal_pct DOUBLE PRECISION CHECK (grasa_corporal_pct IS NULL OR (grasa_corporal_pct >= 0 AND grasa_corporal_pct <= 100)),
    masa_muscular_kg DOUBLE PRECISION CHECK (masa_muscular_kg IS NULL OR (masa_muscular_kg >= 0 AND masa_muscular_kg <= 300)),
    cintura_cm DOUBLE PRECISION CHECK (cintura_cm IS NULL OR (cintura_cm > 0 AND cintura_cm <= 300))
);

CREATE INDEX idx_mediciones_corporales_cliente_id ON mediciones_corporales (cliente_id);
CREATE INDEX idx_mediciones_corporales_deleted_at ON mediciones_corporales (deleted_at);

CREATE TABLE registros_alimentacion (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    nombre VARCHAR(200) NOT NULL,
    marca VARCHAR(200),
    codigo_producto VARCHAR(32),
    cantidad_gramos DOUBLE PRECISION NOT NULL CHECK (cantidad_gramos > 0 AND cantidad_gramos <= 5000),
    calorias_kcal DOUBLE PRECISION NOT NULL CHECK (calorias_kcal >= 0 AND calorias_kcal <= 10000),
    proteina_g DOUBLE PRECISION NOT NULL CHECK (proteina_g >= 0 AND proteina_g <= 1000),
    carbohidratos_g DOUBLE PRECISION NOT NULL CHECK (carbohidratos_g >= 0 AND carbohidratos_g <= 1000),
    grasa_g DOUBLE PRECISION NOT NULL CHECK (grasa_g >= 0 AND grasa_g <= 1000),
    consumido_en TIMESTAMPTZ NOT NULL,
    fuente TEXT NOT NULL DEFAULT 'manual'
);

CREATE INDEX idx_registros_alimentacion_cliente_fecha ON registros_alimentacion (cliente_id, consumido_en);
CREATE INDEX idx_registros_alimentacion_deleted_at ON registros_alimentacion (deleted_at);

CREATE TABLE sesiones_entrenamiento (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    rutina_id BIGINT REFERENCES rutinas(id),
    rutina_titulo TEXT,
    dia INTEGER CHECK (dia BETWEEN 1 AND 7),
    clave_registro VARCHAR(80),
    duracion_minutos BIGINT NOT NULL CHECK (duracion_minutos BETWEEN 1 AND 600),
    calorias_estimadas DOUBLE PRECISION CHECK (calorias_estimadas IS NULL OR calorias_estimadas >= 0),
    completada_en TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_sesiones_entrenamiento_cliente_fecha ON sesiones_entrenamiento (cliente_id, completada_en);
CREATE UNIQUE INDEX idx_sesiones_cliente_clave ON sesiones_entrenamiento (cliente_id, clave_registro);
CREATE INDEX idx_sesiones_entrenamiento_deleted_at ON sesiones_entrenamiento (deleted_at);

ALTER TABLE resultados_entrenamiento
    ADD COLUMN sesion_id BIGINT REFERENCES sesiones_entrenamiento(id),
    ADD COLUMN numero_serie INTEGER CHECK (numero_serie BETWEEN 1 AND 100);
CREATE INDEX idx_resultados_entrenamiento_sesion_id ON resultados_entrenamiento (sesion_id);

CREATE TABLE comentarios_entrenamiento (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    resultado_entrenamiento_id BIGINT NOT NULL REFERENCES resultados_entrenamiento(id),
    entrenador_id BIGINT NOT NULL REFERENCES entrenadores(id),
    texto VARCHAR(2000) NOT NULL
);

CREATE INDEX idx_comentarios_entrenamiento_resultado_entrenamiento_id ON comentarios_entrenamiento (resultado_entrenamiento_id);
CREATE INDEX idx_comentarios_entrenamiento_entrenador_id ON comentarios_entrenamiento (entrenador_id);
CREATE INDEX idx_comentarios_entrenamiento_deleted_at ON comentarios_entrenamiento (deleted_at);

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

CREATE TABLE eventos_embudo (
    id BIGSERIAL PRIMARY KEY,
    visitante_id TEXT NOT NULL UNIQUE,
    usuario_id BIGINT,
    cliente_id BIGINT,
    origen TEXT NOT NULL,
    cupon TEXT,
    acepta_contacto BOOLEAN NOT NULL DEFAULT FALSE,
    correo_contacto TEXT,
    fecha_llegada TIMESTAMPTZ NOT NULL,
    fecha_registro TIMESTAMPTZ,
    fecha_completado TIMESTAMPTZ,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ
);

CREATE INDEX idx_eventos_embudo_usuario_id ON eventos_embudo (usuario_id);
CREATE INDEX idx_eventos_embudo_cliente_id ON eventos_embudo (cliente_id);

CREATE TABLE ordenes_pago (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    cliente_id BIGINT NOT NULL REFERENCES clientes(id),
    plan TEXT NOT NULL,
    metodo_pago TEXT NOT NULL DEFAULT 'tarjeta'
        CHECK (metodo_pago IN ('tarjeta', 'deuna', 'efectivo')),
    monto_original_centavos BIGINT NOT NULL CHECK (monto_original_centavos > 0),
    descuento_centavos BIGINT NOT NULL DEFAULT 0 CHECK (descuento_centavos >= 0),
    monto_final_centavos BIGINT NOT NULL CHECK (monto_final_centavos > 0),
    cupon TEXT,
    ultimos_cuatro TEXT NOT NULL DEFAULT '',
    clave_idempotencia TEXT NOT NULL UNIQUE,
    estado TEXT NOT NULL DEFAULT 'pendiente'
        CHECK (estado IN ('pendiente', 'pagada', 'rechazada', 'cancelada', 'vencida')),
    detalle_estado TEXT,
    vence_en TIMESTAMPTZ
);

CREATE INDEX idx_ordenes_pago_cliente_id ON ordenes_pago (cliente_id);
