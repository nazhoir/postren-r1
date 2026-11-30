-- Deterministic synthetic seed for R1 pilot (PL-038), better-auth shaped (PL-044).
-- Ids are UUIDv7 stored as text, derived from 2026-11-29T00:00:00Z + sequence.
-- NIK/KK ciphertext stays NULL: keys are runtime secrets (Q7), filled on write.
-- Safe to re-run (idempotent via ON CONFLICT DO NOTHING) and compatible with
-- migration 000010_remediation_hardening.
-- No static session tokens are seeded; sessions are created dynamically on login.
BEGIN;
SET LOCAL app.foundation_id = '01a22499-f801-7001-8188-939ea9b4bfca';

INSERT INTO foundation (id, name, subdomain, updated_at) VALUES
  ('01a22499-f801-7001-8188-939ea9b4bfca', 'Postren Foundation Pilot', 'pilot', now())
ON CONFLICT DO NOTHING;

INSERT INTO "user" (id, foundation_id, niy, name, email, email_verified, role, username, birth_place, birth_date, pii_key_version, updated_at) VALUES
  ('01a22499-f809-7009-89b0-bbc6d1dce7f2', '01a22499-f801-7001-8188-939ea9b4bfca', '20260001', 'Alya Rahma', 'alya@pilot.postren.example', true, 'student', '20260001', 'Bandung', '2015-03-12', 1, now()),
  ('01a22499-f80a-700a-8ad5-e0ebf6010c17', '01a22499-f801-7001-8188-939ea9b4bfca', '20260002', 'Bima Prakoso', 'bima@pilot.postren.example', true, 'student', '20260002', 'Bandung', '2015-05-21', 1, now()),
  ('01a22499-f80b-700b-8bfa-05101b26313c', '01a22499-f801-7001-8188-939ea9b4bfca', '20260003', 'Citra Dewi', 'citra@pilot.postren.example', true, 'student', '20260003', 'Bandung', '2015-07-02', 1, now()),
  ('01a22499-f80c-700c-8c1f-2a35404b5661', '01a22499-f801-7001-8188-939ea9b4bfca', '20260004', 'Daffa Aditya', 'daffa@pilot.postren.example', true, 'student', '20260004', 'Bandung', '2015-09-18', 1, now()),
  ('01a22499-f80d-700d-8d44-4f5a65707b86', '01a22499-f801-7001-8188-939ea9b4bfca', '20260005', 'Elsa Putri', 'elsa@pilot.postren.example', true, 'student', '20260005', 'Bandung', '2015-11-05', 1, now()),
  ('01a22499-f80e-700e-8e69-747f8a95a0ab', '01a22499-f801-7001-8188-939ea9b4bfca', '20260006', 'Fathan Mubina', 'fathan@pilot.postren.example', true, 'student', '20260006', 'Bandung', '2016-01-14', 1, now()),
  ('01a22499-f80f-700f-8f8e-99a4afbac5d0', '01a22499-f801-7001-8188-939ea9b4bfca', '20260007', 'Gina Kartika', 'gina@pilot.postren.example', true, 'student', '20260007', 'Bandung', '2016-02-27', 1, now()),
  ('01a22499-f810-7010-90b3-bec9d4dfeaf5', '01a22499-f801-7001-8188-939ea9b4bfca', '20260008', 'Hafiz Ramadhan', 'hafiz@pilot.postren.example', true, 'student', '20260008', 'Bandung', '2016-04-09', 1, now()),
  ('01a22499-f811-7011-91d8-e3eef9040f1a', '01a22499-f801-7001-8188-939ea9b4bfca', '20260009', 'Intan Maharani', 'intan@pilot.postren.example', true, 'student', '20260009', 'Bandung', '2016-06-16', 1, now()),
  ('01a22499-f812-7012-92fd-08131e29343f', '01a22499-f801-7001-8188-939ea9b4bfca', '20260010', 'Jihan Aulia', 'jihan@pilot.postren.example', true, 'student', '20260010', 'Bandung', '2016-08-23', 1, now()),
  ('01a22499-f813-7013-9322-2d38434e5964', '01a22499-f801-7001-8188-939ea9b4bfca', '20260011', 'Kirana Putri', 'kirana@pilot.postren.example', true, 'student', '20260011', 'Bandung', '2016-10-11', 1, now()),
  ('01a22499-f814-7014-9447-525d68737e89', '01a22499-f801-7001-8188-939ea9b4bfca', '20260012', 'Lukman Hakim', 'lukman@pilot.postren.example', true, 'student', '20260012', 'Bandung', '2016-12-01', 1, now()),
  ('01a22499-f815-7015-956c-77828d98a3ae', '01a22499-f801-7001-8188-939ea9b4bfca', '20260013', 'Maya Sari', 'maya@pilot.postren.example', true, 'student', '20260013', 'Bandung', '2017-01-19', 1, now()),
  ('01a22499-f816-7016-9691-9ca7b2bdc8d3', '01a22499-f801-7001-8188-939ea9b4bfca', '20260014', 'Naufal Hidayat', 'naufal@pilot.postren.example', true, 'student', '20260014', 'Bandung', '2017-03-08', 1, now()),
  ('01a22499-f817-7017-97b6-c1ccd7e2edf8', '01a22499-f801-7001-8188-939ea9b4bfca', '20260015', 'Oktavia Wulandari', 'oktavia@pilot.postren.example', true, 'student', '20260015', 'Bandung', '2017-05-25', 1, now()),
  ('01a22499-f818-7018-98db-e6f1fc07121d', '01a22499-f801-7001-8188-939ea9b4bfca', '20260016', 'Putra Nugraha', 'putra@pilot.postren.example', true, 'student', '20260016', 'Bandung', '2017-07-13', 1, now()),
  ('01a22499-f819-7019-9900-0b16212c3742', '01a22499-f801-7001-8188-939ea9b4bfca', '20260017', 'Qori Azhar', 'qori@pilot.postren.example', true, 'student', '20260017', 'Bandung', '2017-09-30', 1, now()),
  ('01a22499-f81a-701a-9a25-303b46515c67', '01a22499-f801-7001-8188-939ea9b4bfca', '20260018', 'Rani Puspita', 'rani@pilot.postren.example', true, 'student', '20260018', 'Bandung', '2017-11-17', 1, now()),
  ('01a22499-f81b-701b-9b4a-55606b76818c', '01a22499-f801-7001-8188-939ea9b4bfca', '20260019', 'Salma Amalia', 'salma@pilot.postren.example', true, 'student', '20260019', 'Bandung', '2018-01-04', 1, now()),
  ('01a22499-f81c-701c-9c6f-7a85909ba6b1', '01a22499-f801-7001-8188-939ea9b4bfca', '20260020', 'Tegar Setiawan', 'tegar@pilot.postren.example', true, 'student', '20260020', 'Bandung', '2018-03-22', 1, now()),
  ('01a22499-f81d-701d-9d94-9faab5c0cbd6', '01a22499-f801-7001-8188-939ea9b4bfca', '20260021', 'Andi Saputra', 'andi@pilot.postren.example', true, 'staff', '20260021', 'Bandung', '1988-04-10', 1, now()),
  ('01a22499-f81e-701e-9eb9-c4cfdae5f0fb', '01a22499-f801-7001-8188-939ea9b4bfca', '20260022', 'Budi Santoso', 'budi@pilot.postren.example', true, 'staff', '20260022', 'Bandung', '1990-06-15', 1, now()),
  ('01a22499-f81f-701f-9fde-e9f4ff0a1520', '01a22499-f801-7001-8188-939ea9b4bfca', '20260023', 'Cahyo Wibowo', 'cahyo@pilot.postren.example', true, 'staff', '20260023', 'Bandung', '1992-08-20', 1, now()),
  ('01a22499-f820-7020-a003-0e19242f3a45', '01a22499-f801-7001-8188-939ea9b4bfca', '20260024', 'Dewi Anggraini', 'dewi@pilot.postren.example', true, 'teacher', '20260024', 'Bandung', '1994-10-25', 1, now()),
  ('01a22499-f821-7021-a128-333e49545f6a', '01a22499-f801-7001-8188-939ea9b4bfca', '20260025', 'Eko Prasetyo', 'eko@pilot.postren.example', true, 'teacher', '20260025', 'Bandung', '1996-12-30', 1, now()),
  ('01a22499-f822-7022-a24d-58636e79848f', '01a22499-f801-7001-8188-939ea9b4bfca', '20260026', 'Sari Wulandari', 'sari@pilot.postren.example', true, 'guardian', '20260026', 'Bandung', '1979-02-14', 1, now()),
  ('01a22499-f823-7023-a372-7d88939ea9b4', '01a22499-f801-7001-8188-939ea9b4bfca', '20260027', 'Joko Purnomo', 'joko@pilot.postren.example', true, 'guardian', '20260027', 'Bandung', '1977-05-19', 1, now()),
  ('01a22499-f824-7024-a497-a2adb8c3ced9', '01a22499-f801-7001-8188-939ea9b4bfca', '20260028', 'Rina Handayani', 'rina@pilot.postren.example', true, 'guardian', '20260028', 'Bandung', '1981-09-24', 1, now())
ON CONFLICT DO NOTHING;

-- Credential accounts: 6 distinct per-account random-salt Argon2id hashes
-- generated by packages/application.HashPassword (dev/test fixture only).
INSERT INTO account (id, account_id, provider_id, user_id, foundation_id, password, must_change_password, status, claimed_at, updated_at) VALUES
  ('01a22499-f82f-702f-af2e-39444f5a6570', '01a22499-f81d-701d-9d94-9faab5c0cbd6', 'credential', '01a22499-f81d-701d-9d94-9faab5c0cbd6', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$s9eRIPt5eN2VeFwXmxLJCQ$Vz5f67VtYRulWUCGwrozneL+xGG+roUbNVsWwx8trjE', false, 'active', now(), now()),
  ('01a22499-f830-7030-b053-5e69747f8a95', '01a22499-f81e-701e-9eb9-c4cfdae5f0fb', 'credential', '01a22499-f81e-701e-9eb9-c4cfdae5f0fb', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$s+BbPfzw5BVzrYJcAExD3w$1qpihKxtb/jD+gHqkhKN8AkRR6wS3zio4c+iwfRCWgM', false, 'active', now(), now()),
  ('01a22499-f831-7031-b178-838e99a4afba', '01a22499-f81f-701f-9fde-e9f4ff0a1520', 'credential', '01a22499-f81f-701f-9fde-e9f4ff0a1520', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$YRdRroICuwkXK7wDjI///w$LNL8tARdvhO77MlFS42JtbTYWipWWJ7Kb1l4C6dGdK8', false, 'active', now(), now()),
  ('01a22499-f832-7032-b29d-a8b3bec9d4df', '01a22499-f820-7020-a003-0e19242f3a45', 'credential', '01a22499-f820-7020-a003-0e19242f3a45', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$VqXuJf5agvxhTMRzewu1MQ$p6+wIrfPE4EiZmCj0Ur+e1okd5yoPHkbBgB3/UhcmTo', false, 'active', now(), now()),
  ('01a22499-f833-7033-b3c2-cdd8e3eef904', '01a22499-f821-7021-a128-333e49545f6a', 'credential', '01a22499-f821-7021-a128-333e49545f6a', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$dlIdV7b+CxaRl6dAJlmNgg$cdPkpfDtJKQQr/fYDP3Q5Eg0okQFipDbzSP+gaMz0Qc', false, 'active', now(), now()),
  ('01a22499-f834-7034-b4e7-f2fd08131e29', '01a22499-f822-7022-a24d-58636e79848f', 'credential', '01a22499-f822-7022-a24d-58636e79848f', '01a22499-f801-7001-8188-939ea9b4bfca', 'argon2id$1$65536$4$9lbmFFbDa+tgtLCLqpFPvA$yrfpnNHd/Yn9E8CrX2JhZP4+k7oKjYkV7H1wZO/Kj1A', false, 'active', now(), now())
ON CONFLICT DO NOTHING;

INSERT INTO institution (id, foundation_id, name, type, education_level, updated_at) VALUES
  ('01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f801-7001-8188-939ea9b4bfca', 'Postren Elementary', 'school', 'SD', now()),
  ('01a22499-f803-7003-83d2-dde8f3fe0914', '01a22499-f801-7001-8188-939ea9b4bfca', 'Postren Middle School', 'school', 'SMP', now())
ON CONFLICT DO NOTHING;

-- Insert parent positions before child positions so composite self-FK is satisfied.
INSERT INTO position (id, foundation_id, name, parent_id, updated_at) VALUES
  ('01a22499-f804-7004-84f7-020d18232e39', '01a22499-f801-7001-8188-939ea9b4bfca', 'Foundation Admin', NULL, now()),
  ('01a22499-f806-7006-8641-4c57626d7883', '01a22499-f801-7001-8188-939ea9b4bfca', 'Treasurer', NULL, now()),
  ('01a22499-f807-7007-8766-717c87929da8', '01a22499-f801-7001-8188-939ea9b4bfca', 'Teacher', NULL, now()),
  ('01a22499-f808-7008-888b-96a1acb7c2cd', '01a22499-f801-7001-8188-939ea9b4bfca', 'Guardian', NULL, now())
ON CONFLICT DO NOTHING;

INSERT INTO position (id, foundation_id, name, parent_id, updated_at) VALUES
  ('01a22499-f805-7005-851c-27323d48535e', '01a22499-f801-7001-8188-939ea9b4bfca', 'Institution Head', '01a22499-f807-7007-8766-717c87929da8', now())
ON CONFLICT DO NOTHING;

INSERT INTO position_permission (id, foundation_id, position_id, action, scope, effect, updated_at) VALUES
  ('01a22499-f860-7060-a011-000000000001', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f804-7004-84f7-020d18232e39', '*', 'foundation', 'allow', now()),
  ('01a22499-f861-7061-a122-000000000002', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f805-7005-851c-27323d48535e', 'academic:manage', 'institution', 'allow', now()),
  ('01a22499-f862-7062-a233-000000000003', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f806-7006-8641-4c57626d7883', 'payment:record', 'institution', 'allow', now()),
  ('01a22499-f863-7063-a344-000000000004', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f807-7007-8766-717c87929da8', 'attendance:record', 'classroom', 'allow', now()),
  ('01a22499-f864-7064-a455-000000000005', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f808-7008-888b-96a1acb7c2cd', 'student:read', 'self', 'allow', now()),
  ('01a22499-f865-7065-a566-000000000006', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f808-7008-888b-96a1acb7c2cd', 'payment:record', 'institution', 'deny', now()),
  -- R1 web routes: the seeded Admin Yayasan (Foundation Admin) and Staf/TU
  -- (Institution Head) need explicit granular grants after TASK-013 RBAC.
  ('01a22499-f869-7069-a011-00000000000a', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f804-7004-84f7-020d18232e39', 'institution:manage', 'foundation', 'allow', now()),
  ('01a22499-f86a-706a-a022-00000000000b', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f804-7004-84f7-020d18232e39', 'position:manage', 'foundation', 'allow', now()),
  ('01a22499-f86b-706b-a033-00000000000c', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f805-7005-851c-27323d48535e', 'institution:manage', 'foundation', 'allow', now()),
  ('01a22499-f86c-706c-a044-00000000000d', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f805-7005-851c-27323d48535e', 'position:manage', 'foundation', 'allow', now())
ON CONFLICT DO NOTHING;

INSERT INTO academic_year (id, foundation_id, institution_id, name, active, updated_at) VALUES
  ('01a22499-f825-7025-a5bc-c7d2dde8f3fe', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '2025/2026', false, now()),
  ('01a22499-f826-7026-a6e1-ecf7020d1823', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '2026/2027', true, now())
ON CONFLICT DO NOTHING;

INSERT INTO classroom (id, foundation_id, institution_id, academic_year_id, name, capacity, homeroom_teacher_id, updated_at) VALUES
  ('01a22499-f827-7027-a706-111c27323d48', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f826-7026-a6e1-ecf7020d1823', '1A', 24, '01a22499-f820-7020-a003-0e19242f3a45', now()),
  ('01a22499-f828-7028-a82b-36414c57626d', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f826-7026-a6e1-ecf7020d1823', '1B', 24, '01a22499-f821-7021-a128-333e49545f6a', now())
ON CONFLICT DO NOTHING;

INSERT INTO subject (id, foundation_id, institution_id, name, passing_score, weight, updated_at) VALUES
  ('01a22499-f829-7029-a950-5b66717c8792', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', 'Mathematics', 75, 1.00, now()),
  ('01a22499-f82a-702a-aa75-808b96a1acb7', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', 'Indonesian', 75, 1.00, now()),
  ('01a22499-f82b-702b-ab9a-a5b0bbc6d1dc', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', 'Science', 70, 1.00, now())
ON CONFLICT DO NOTHING;

INSERT INTO major (id, foundation_id, institution_id, name, quota, active, updated_at) VALUES
  ('01a22499-f82c-702c-acbf-cad5e0ebf601', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f803-7003-83d2-dde8f3fe0914', 'Science', 12, true, now())
ON CONFLICT DO NOTHING;

INSERT INTO assignment (id, foundation_id, user_id, institution_id, position_id, valid_from, updated_at) VALUES
  ('01a22499-f83d-703d-bd34-3f4a55606b76', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f81d-701d-9d94-9faab5c0cbd6', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f804-7004-84f7-020d18232e39', '2026-01-01', now()),
  ('01a22499-f83e-703e-be59-646f7a85909b', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f81e-701e-9eb9-c4cfdae5f0fb', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f805-7005-851c-27323d48535e', '2026-01-01', now()),
  ('01a22499-f83f-703f-bf7e-89949faab5c0', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f81f-701f-9fde-e9f4ff0a1520', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f806-7006-8641-4c57626d7883', '2026-01-01', now()),
  ('01a22499-f840-7040-80a3-aeb9c4cfdae5', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f820-7020-a003-0e19242f3a45', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f807-7007-8766-717c87929da8', '2026-01-01', now()),
  ('01a22499-f841-7041-81c8-d3dee9f4ff0a', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f821-7021-a128-333e49545f6a', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f807-7007-8766-717c87929da8', '2026-01-01', now()),
  ('01a22499-f842-7042-82ed-f8030e19242f', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f820-7020-a003-0e19242f3a45', '01a22499-f803-7003-83d2-dde8f3fe0914', '01a22499-f807-7007-8766-717c87929da8', '2026-01-01', now()),
  ('01a22499-f843-7043-8312-1d28333e4954', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f821-7021-a128-333e49545f6a', '01a22499-f803-7003-83d2-dde8f3fe0914', '01a22499-f807-7007-8766-717c87929da8', '2026-01-01', now()),
  ('01a22499-f844-7044-8437-424d58636e79', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f81d-701d-9d94-9faab5c0cbd6', '01a22499-f803-7003-83d2-dde8f3fe0914', '01a22499-f807-7007-8766-717c87929da8', '2026-01-01', now()),
  ('01a22499-f845-7045-855c-67727d88939e', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f823-7023-a372-7d88939ea9b4', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f808-7008-888b-96a1acb7c2cd', '2026-01-01', now()),
  ('01a22499-f846-7046-8681-8c97a2adb8c3', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f824-7024-a497-a2adb8c3ced9', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f808-7008-888b-96a1acb7c2cd', '2026-01-01', now()),
  ('01a22499-f847-7047-87a6-b1bcc7d2dde8', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f822-7022-a24d-58636e79848f', '01a22499-f803-7003-83d2-dde8f3fe0914', '01a22499-f808-7008-888b-96a1acb7c2cd', '2026-01-01', now())
ON CONFLICT DO NOTHING;

INSERT INTO guardian_student (id, foundation_id, guardian_user_id, student_user_id, relationship, is_primary, updated_at) VALUES
  ('01a22499-f866-7066-a677-000000000007', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f822-7022-a24d-58636e79848f', '01a22499-f809-7009-89b0-bbc6d1dce7f2', 'mother', true, now()),
  ('01a22499-f867-7067-a788-000000000008', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f823-7023-a372-7d88939ea9b4', '01a22499-f80a-700a-8ad5-e0ebf6010c17', 'father', true, now()),
  ('01a22499-f868-7068-a899-000000000009', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f824-7024-a497-a2adb8c3ced9', '01a22499-f80b-700b-8bfa-05101b26313c', 'guardian', true, now())
ON CONFLICT DO NOTHING;

INSERT INTO classroom_enrollment (id, foundation_id, classroom_id, student_user_id, major_id, updated_at) VALUES
  ('01a22499-f869-7069-a9aa-000000000010', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f827-7027-a706-111c27323d48', '01a22499-f809-7009-89b0-bbc6d1dce7f2', NULL, now()),
  ('01a22499-f86a-706a-aabb-000000000011', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f827-7027-a706-111c27323d48', '01a22499-f80a-700a-8ad5-e0ebf6010c17', NULL, now()),
  ('01a22499-f86b-706b-abcc-000000000012', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f828-7028-a82b-36414c57626d', '01a22499-f80b-700b-8bfa-05101b26313c', NULL, now())
ON CONFLICT DO NOTHING;

INSERT INTO consent (id, foundation_id, user_id, purpose, status, expires_at) VALUES
  ('01a22499-f848-7048-88cb-d6e1ecf7020d', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f809-7009-89b0-bbc6d1dce7f2', 'admission', 'granted', now() + interval '5 years'),
  ('01a22499-f849-7049-89f0-fb06111c2732', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f80a-700a-8ad5-e0ebf6010c17', 'admission', 'granted', now() + interval '5 years'),
  ('01a22499-f84a-704a-8a15-202b36414c57', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f80b-700b-8bfa-05101b26313c', 'admission', 'declined', now() + interval '5 years')
ON CONFLICT DO NOTHING;

INSERT INTO invoice (id, foundation_id, institution_id, user_id, number, amount, currency, status, due_date, updated_at) VALUES
  ('01a22499-f85d-705d-9dd4-dfeaf5000b16', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f809-7009-89b0-bbc6d1dce7f2', 'INV-2026-0001', 250000.00, 'IDR', 'paid', '2026-07-10', now()),
  ('01a22499-f85e-705e-9ef9-040f1a25303b', '01a22499-f801-7001-8188-939ea9b4bfca', '01a22499-f802-7002-82ad-b8c3ced9e4ef', '01a22499-f80a-700a-8ad5-e0ebf6010c17', 'INV-2026-0002', 250000.00, 'IDR', 'unpaid', '2026-08-10', now())
ON CONFLICT DO NOTHING;

COMMIT;
