BEGIN;
UPDATE plantillas_rutina SET titulo = 'Técnica de piernas (demo)'
WHERE titulo = U&'T\FFFDcnica de piernas (demo)';

UPDATE rutinas SET titulo = 'Técnica de piernas (demo)'
WHERE titulo = U&'T\FFFDcnica de piernas (demo)';

UPDATE plantillas_rutina SET descripcion = 'Plantilla del entrenador para una próxima sesión.'
WHERE descripcion = U&'Plantilla del entrenador para una pr\FFFDxima sesi\FFFDn.';

UPDATE rutinas SET descripcion = 'Plantilla del entrenador para una próxima sesión.'
WHERE descripcion = U&'Plantilla del entrenador para una pr\FFFDxima sesi\FFFDn.';

UPDATE rutinas SET descripcion = 'Plan asignado por el entrenador para revisar técnica y constancia.'
WHERE descripcion = U&'Plan asignado por el entrenador para revisar t\FFFDcnica y constancia.';

UPDATE rutina_ejercicios SET notas = 'Mantén un ritmo controlado'
WHERE notas = U&'Mant\FFFDn un ritmo controlado';

UPDATE plantillas_rutina_ejercicios SET notas = 'Mantén un ritmo controlado'
WHERE notas = U&'Mant\FFFDn un ritmo controlado';

UPDATE clientes SET objetivo = 'Ganar fuerza y mejorar la técnica'
WHERE objetivo = U&'Ganar fuerza y mejorar la t\FFFDcnica';

UPDATE resultados_entrenamiento SET notas = 'Mantengo buena técnica en las tres series.'
WHERE notas = U&'Mantengo buena t\FFFDcnica en las tres series.';
UPDATE comentarios_entrenamiento
SET texto = 'Buen control. En la siguiente sesión mantén el ritmo e intenta repetir las tres series.'
WHERE texto = U&'Buen control. En la siguiente sesi\FFFDn mant\FFFDn el ritmo e intenta repetir las tres series.';
COMMIT;
