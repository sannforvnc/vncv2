begin;
set local search_path=zeta,public;
insert into products(category,title,cpu,ram,price) select 'VPS','VPS Cloud '||n,c,r,p from (values(1,1,1,25000),(2,1,2,35000),(3,2,2,45000),(4,2,4,65000),(5,4,4,95000),(6,4,8,145000),(7,8,16,275000),(8,8,32,425000),(9,16,32,650000)) v(n,c,r,p);
insert into products(category,title,days,price) select 'J2ME','Emulator '||d||' Hari',d,p from (values(1,3000),(3,8000),(7,15000),(14,25000),(30,45000),(60,80000))v(d,p);
insert into products(category,title,price,description) values
('Hosting','Starter',15000,'1 website · 1 GB'),('Hosting','Basic',25000,'2 website · 3 GB'),('Hosting','Standard',40000,'5 website · 5 GB'),('Hosting','Business',75000,'10 website · 10 GB'),('Hosting','Premium',125000,'25 website · 20 GB'),('Hosting','Enterprise',null,'Kustom'),
('Cloud','Small',30000,''),('Cloud','Medium',75000,''),('Cloud','Large',150000,''),('Cloud','Enterprise',null,'Kustom'),
('cPanel','Solo',45000,''),('cPanel','Admin',90000,''),('cPanel','Pro',150000,''),('cPanel','Premier',250000,'');
commit;
