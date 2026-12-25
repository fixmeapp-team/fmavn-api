# Provinces and wards

`provinces.csv` and `wards.csv` hold the 34 provinces and 3,321 wards, communes and special zones of Vietnam's two administrative levels ([contracts ADR 0006](https://github.com/fixmeapp-team/fmavn-contracts/blob/main/docs/adr/0006-province-and-ward-geography.md)). The program contains them; `geo:load` writes them to the database.

- **Source:** [thanglequoc/vietnamese-provinces-database](https://github.com/thanglequoc/vietnamese-provinces-database) 5.2.0, commit `8b78ba5118715e1fa81769286724db79346abf52`, built from data of the General Statistics Office. It includes the changes up to resolution 388/NQ-UBTVQH16. MIT license, see [LICENSE](LICENSE).
- **Changed here:** only the columns we need, sorted by code; the name of `06325` starts with a capital letter.
- **Compared** with a second public list on 2026-12-25: the same codes, each in the same province. 22 units are a ward here and a commune there (12 in Bắc Ninh, 10 in Đồng Nai), because that list does not have the changes of 2026 yet.

To update: change the files, adjust the numbers in `geo/geo_test.go`, deploy, and run `geo:load`. It never deletes a unit, because addresses may refer to it; it warns about units that are no longer in the files.
