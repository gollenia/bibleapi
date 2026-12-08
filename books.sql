-- Add metadata for books with verses in a VPL-style database.
-- Existing rows are preserved. Chapter counts are calculated by the API from verses.
BEGIN;
CREATE TABLE IF NOT EXISTS books (
  id INTEGER PRIMARY KEY,
  code TEXT NOT NULL UNIQUE,
  short_name TEXT NOT NULL,
  long_name TEXT NOT NULL,
  section TEXT NOT NULL,
  "order" INTEGER NOT NULL,
  testament TEXT NOT NULL,
  number INTEGER NOT NULL
);
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 10,'GEN','genesis','Genesis','law',100,'ot',1 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'GEN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 20,'EXO','exodus','Exodus','law',200,'ot',2 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'EXO');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 30,'LEV','levitikus','Levitikus','law',300,'ot',3 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'LEV');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 40,'NUM','numeri','Numeri','law',400,'ot',4 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'NUM');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 50,'DEU','deuteronomium','Deuteronomium','law',500,'ot',5 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'DEU');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 60,'JOS','josua','Josua','history',600,'ot',6 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JOS');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 70,'JDG','richter','Richter','history',700,'ot',7 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JDG');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 80,'RUT','rut','Rut','history',800,'ot',8 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'RUT');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 90,'1SA','1samuel','1. Samuel','history',900,'ot',9 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1SA');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 100,'2SA','2samuel','2. Samuel','history',1000,'ot',10 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2SA');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 110,'1KI','1koenige','1. Könige','history',1100,'ot',11 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1KI');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 120,'2KI','2koenige','2. Könige','history',1200,'ot',12 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2KI');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 130,'1CH','1chronik','1. Chronik','history',1300,'ot',13 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1CH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 140,'2CH','2chronik','2. Chronik','history',1400,'ot',14 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2CH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 150,'EZR','esra','Esra','history',1500,'ot',15 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'EZR');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 160,'NEH','nehemia','Nehemia','history',1600,'ot',16 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'NEH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 190,'EST','esther','Esther','history',1700,'ot',17 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'EST');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 220,'JOB','hiob','Hiob','wisdom',1800,'ot',18 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JOB');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 230,'PSA','psalmen','Psalmen','wisdom',1900,'ot',19 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'PSA');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 240,'PRO','sprueche','Sprüche','wisdom',2000,'ot',20 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'PRO');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 250,'ECC','prediger','Prediger','wisdom',2100,'ot',21 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ECC');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 260,'SNG','hohelied','Hohelied','wisdom',2200,'ot',22 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'SNG');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 290,'ISA','jesaja','Jesaja','major',2300,'ot',23 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ISA');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 300,'JER','jeremia','Jeremia','major',2400,'ot',24 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JER');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 310,'LAM','klagelieder','Klagelieder','major',2500,'ot',25 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'LAM');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 330,'EZK','hesekiel','Hesekiel','major',2600,'ot',26 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'EZK');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 340,'DAN','daniel','Daniel','major',2700,'ot',27 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'DAN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 350,'HOS','hosea','Hosea','minor',2800,'ot',28 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'HOS');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 360,'JOL','joel','Joel','minor',2900,'ot',29 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JOL');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 370,'AMO','amos','Amos','minor',3000,'ot',30 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'AMO');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 380,'OBA','obadja','Obadja','minor',3100,'ot',31 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'OBA');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 390,'JON','jona','Jona','minor',3200,'ot',32 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JON');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 400,'MIC','micha','Micha','minor',3300,'ot',33 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'MIC');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 410,'NAM','nahum','Nahum','minor',3400,'ot',34 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'NAM');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 420,'HAB','habakkuk','Habakkuk','minor',3500,'ot',35 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'HAB');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 430,'ZEP','zephania','Zephania','minor',3600,'ot',36 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ZEP');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 440,'HAG','haggai','Haggai','minor',3700,'ot',37 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'HAG');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 450,'ZEC','sacharia','Sacharja','minor',3800,'ot',38 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ZEC');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 460,'MAL','maleachi','Maleachi','minor',3900,'ot',39 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'MAL');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 470,'MAT','matthaeus','Matthäus','gospel',4000,'nt',40 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'MAT');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 480,'MRK','markus','Markus','gospel',4100,'nt',41 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'MRK');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 490,'LUK','lukas','Lukas','gospel',4200,'nt',42 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'LUK');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 500,'JHN','johannes','Johannes','gospel',4300,'nt',43 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JHN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 510,'ACT','apostelgeschichte','Apostelgeschichte','acts',4400,'nt',44 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ACT');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 520,'ROM','roemer','Römer','pauline',4500,'nt',45 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'ROM');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 530,'1CO','1korinther','1. Korinther','pauline',4600,'nt',46 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1CO');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 540,'2CO','2korinther','2. Korinther','pauline',4700,'nt',47 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2CO');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 550,'GAL','galater','Galater','pauline',4800,'nt',48 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'GAL');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 560,'EPH','epheser','Epheser','pauline',4900,'nt',49 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'EPH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 570,'PHP','philipper','Philipper','pauline',5000,'nt',50 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'PHP');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 580,'COL','kolosser','Kolosser','pauline',5100,'nt',51 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'COL');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 590,'1TH','1thessalonicher','1. Thessalonicher','pauline',5200,'nt',52 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1TH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 600,'2TH','2thessalonicher','2. Thessalonicher','pauline',5300,'nt',53 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2TH');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 610,'1TI','1timotheus','1. Timotheus','pauline',5400,'nt',54 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1TI');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 620,'2TI','2timotheus','2. Timotheus','pauline',5500,'nt',55 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2TI');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 630,'TIT','titus','Titus','pauline',5600,'nt',56 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'TIT');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 640,'PHM','philemon','Philemon','pauline',5700,'nt',57 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'PHM');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 650,'HEB','hebraeer','Hebräer','general',5800,'nt',58 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'HEB');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 660,'JAS','jakobus','Jakobus','general',5900,'nt',59 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JAS');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 670,'1PE','1petrus','1. Petrus','general',6000,'nt',60 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1PE');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 680,'2PE','2petrus','2. Petrus','general',6100,'nt',61 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2PE');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 690,'1JN','1johannes','1. Johannes','general',6200,'nt',62 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '1JN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 700,'2JN','2johannes','2. Johannes','general',6300,'nt',63 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '2JN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 710,'3JN','3johannes','3. Johannes','general',6400,'nt',64 WHERE EXISTS (SELECT 1 FROM verses WHERE book = '3JN');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 720,'JUD','judas','Judas','general',6500,'nt',65 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'JUD');
INSERT OR IGNORE INTO books (id,code,short_name,long_name,section,"order",testament,number) SELECT 730,'REV','offenbarung','Offenbarung','prophecy',6600,'nt',66 WHERE EXISTS (SELECT 1 FROM verses WHERE book = 'REV');
COMMIT;
