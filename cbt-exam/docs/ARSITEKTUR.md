# Arsitektur
Angular -> REST /api/v1 (Bearer Firebase ID Token) -> Go -> Firestore/Storage.
Role disimpan di custom claim `role` (ADM/GDS/STM). Klien tidak mengakses Firestore langsung.
Backend nantinya: handler -> service -> repository (dipecah mulai Phase 2).

# Rancangan Firestore (baru users dan audit_logs yang dipakai)
| Collection | ID | Field utama |
|---|---|---|
| users | uid | email, name, role, active, identityNumber, createdAt |
| roles, permissions | kode | name, permissions[] |
| academic_years, semesters, faculties, departments, study_programs | auto | code, name, parentId, active |
| classes, subjects | auto | code, name, studyProgramId, credits |
| class_members | classId_uid | classId, userId |
| teaching_assignments | classId_subjectId_uid | teacherId |
| question_banks, questions | auto | ownerId, subjectId, type, options[], weight |
| (subkoleksi) questions/{id}/private/key | key | answerKey, explanation |
| audio_files | auto | ownerId, storagePath, mime, duration |
| exams, exam_schedules | auto | subjectId, classIds[], duration, startAt, endAt, rules |
| exam_questions | examId_questionId | order, weight |
| exam_sessions | examId_uid | status, startedAt, deadline, violationCount |
| exam_answers | sessionId_questionId | answer, revision, savedAt |
| audio_playbacks | sessionId_audioId | status, claimedAt |
| exam_violations, exam_monitoring | auto / sessionId | type, action, serverTime, lastSeen |
| exam_results, exam_grades | sessionId | score, passed, published, reason |
| notifications, announcements | auto | userId/audience, message, readAt |
| audit_logs | auto | userId, role, action, ip, userAgent, createdAt |
| system_settings | kunci | value |

ID gabungan menjamin satu sesi dan satu pemutaran per peserta (transaksi create).
Pagination: cursor (orderBy + startAfter). Retensi usulan: audit 1 tahun, jawaban/nilai sesuai aturan lembaga.
