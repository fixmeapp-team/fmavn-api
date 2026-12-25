-- An invented catalog for development and tests: names, prices and rules are
-- examples, not the real offer. Existing rows stay as they are.

insert into catalog.property_types (id, name, sort_order) values
  ('apartment', '{"vi": "Căn hộ", "en": "Apartment"}', 1),
  ('house', '{"vi": "Nhà phố", "en": "House"}', 2)
on conflict do nothing;

insert into catalog.services (id, name, description, icon_url, image_url, province_codes, week_days, minimum_notice_minutes, maximum_days_ahead, sort_order, is_visible, created_at, updated_at) values
  ('cleaning', '{"vi": "Dọn dẹp nhà", "en": "House cleaning"}', '{"vi": "Dọn dẹp theo giờ", "en": "Cleaning by the hour"}',
   'https://files.example.com/services/cleaning-icon.png', 'https://files.example.com/services/cleaning.jpg',
   '{01,79}', '{1,2,3,4,5,6,7}', 120, 7, 1, true, now(), now()),
  ('repairs', '{"vi": "Sửa điện nước"}', null, null, null, '{79}', '{1,2,3,4,5,6}', 60, null, 2, true, now(), now()),
  ('gardening', '{"vi": "Làm vườn", "en": "Gardening"}', null, null, null, '{01,79}', '{1,2,3,4,5,6,7}', 0, null, 3, false, now(), now())
on conflict do nothing;

insert into catalog.service_options (id, service_id, property_type_id, name, description, working_minutes, price, sort_order, is_visible, created_at, updated_at) values
  ('01938b6e-0001-7000-8000-000000000001', 'cleaning', 'apartment', '{"vi": "2 giờ", "en": "2 hours"}', null, 120, 200000, 1, true, now(), now()),
  ('01938b6e-0001-7000-8000-000000000002', 'cleaning', 'apartment', '{"vi": "3 giờ", "en": "3 hours"}', null, 180, 280000, 2, true, now(), now()),
  ('01938b6e-0001-7000-8000-000000000003', 'cleaning', 'house', '{"vi": "4 giờ", "en": "4 hours"}', null, 240, 400000, 3, true, now(), now()),
  ('01938b6e-0001-7000-8000-000000000004', 'cleaning', 'house', '{"vi": "Cả ngày", "en": "Whole day"}', null, 480, 750000, 4, false, now(), now()),
  ('01938b6e-0001-7000-8000-000000000005', 'repairs', null, '{"vi": "Thay vòi nước", "en": "Replace a tap"}', '{"vi": "Chưa gồm vật tư", "en": "Without material"}', null, 150001, 1, true, now(), now())
on conflict do nothing;

insert into catalog.add_ons (id, name, description, icon_url, working_minutes, maximum_quantity, price, is_visible, created_at, updated_at) values
  ('01938b6e-0002-7000-8000-000000000001', '{"vi": "Ủi đồ", "en": "Ironing"}', null, 'https://files.example.com/add-ons/ironing.png', 60, 3, 50000, true, now(), now()),
  ('01938b6e-0002-7000-8000-000000000002', '{"vi": "Mang dụng cụ", "en": "Bring cleaning tools"}', null, null, 0, 1, 30000, true, now(), now()),
  ('01938b6e-0002-7000-8000-000000000003', '{"vi": "Nấu ăn", "en": "Cooking"}', null, null, 60, 1, 60000, false, now(), now())
on conflict do nothing;

insert into catalog.service_add_ons (service_id, add_on_id, sort_order) values
  ('cleaning', '01938b6e-0002-7000-8000-000000000001', 1),
  ('cleaning', '01938b6e-0002-7000-8000-000000000002', 2),
  ('cleaning', '01938b6e-0002-7000-8000-000000000003', 3)
on conflict do nothing;

insert into catalog.badges (id, name, description, icon_url) values
  ('01938b6e-0003-7000-8000-000000000001', '{"vi": "Có bảo hiểm", "en": "Insured"}', null, null)
on conflict do nothing;

insert into catalog.service_badges (service_id, badge_id, sort_order) values
  ('cleaning', '01938b6e-0003-7000-8000-000000000001', 1)
on conflict do nothing;

insert into catalog.surcharges (id, service_id, option_id, property_type_id, name, starts_on, ends_on, week_days, from_time, until_time, fixed_amount, basis_points, is_active, created_at, updated_at) values
  ('01938b6e-0004-7000-8000-000000000001', 'cleaning', null, null, '{"vi": "Phụ phí buổi tối", "en": "Evening surcharge"}', null, null, '{1,2,3,4,5,6,7}', '18:00', '21:00', 20000, 0, true, now(), now()),
  ('01938b6e-0004-7000-8000-000000000002', 'cleaning', null, 'house', '{"vi": "Phụ phí cuối tuần", "en": "Weekend surcharge"}', null, null, '{6,7}', null, null, 0, 1000, true, now(), now()),
  ('01938b6e-0004-7000-8000-000000000003', 'cleaning', null, null, '{"vi": "Phụ phí Tết", "en": "Tet surcharge"}', '2027-02-05', '2027-02-10', '{1,2,3,4,5,6,7}', null, null, 50000, 5000, true, now(), now())
on conflict do nothing;
