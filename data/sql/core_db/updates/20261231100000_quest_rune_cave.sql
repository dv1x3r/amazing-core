-- +goose Up
-- +goose StatementBegin

-- the second step of the 18 quests of Rune: behind the door is a cave with a treasure chest,
-- Unity 5 has all the files only for the cave 3, Unity 3 has them for six caves

-- the client finds the scene of a minigame by this group
update asset
set asset_group_id = (select id from asset_group where name = 'Main_Scene')
where gsfoid = 9455766863886; -- Scene_Treasure3.unity3d

-- the chest for Unity 3 has the name of an animation inside it
update asset set res_name = 'Treasure Hunt Treasure.unity3d' where gsfoid = 4492205490190;

-- the chest, its OID is in the quest file
insert into asset_container (gsfoid, name)
values (289919226016121128, 'Quest Item Treasure Hunt Treasure');

insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    id,
    (select id from asset where gsfoid = 9460072316942), -- Unity 5
    (select id from asset where gsfoid = 4492205490190), -- Unity 3
    'Treasure Hunt Treasure',
    1
from asset_container
where gsfoid = 289919226016121128;

-- its icon is not in the cache, task022_icon.png is a picture of a treasure chest
insert into asset_container_assetmap (container_id, win_asset_id, res_name, position)
select id, (select id from asset where gsfoid = 4465218289678), 'Treasure Hunt Treasure.icon.png', 2
from asset_container
where gsfoid = 289919226016121128;

-- the places of the chest in the caves go to Zone SpringZone after the treasure places (58-75),
-- the positions are unique, so they move through negative ones
update asset_container_assetmap
set position = -(position + 6)
where container_id = (select id from asset_container where name = 'Zone SpringZone') and position > 75;

update asset_container_assetmap
set position = -position
where container_id = (select id from asset_container where name = 'Zone SpringZone') and position < 0;

with place (position, win_gsfoid, unity3_gsfoid) as (
    values
        (76, null, 4478666276878), -- SS_Treasure001_Spawn_1.unity3d
        (77, null, 4471541202958), -- SS_Treasure002_Spawn_2.unity3d
        (78, 9430030614542, 4478687248398), -- SS_Treasure003_Spawn_1.unity3d
        (79, null, 4490635771918), -- SS_Treasure004_Spawn_1.unity3d
        (80, null, 4631193190414), -- SS_Treasure005_Spawn_1.unity3d
        (81, null, 4631201579022) -- SS_Treasure008_Spawn_1.unity3d
)
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, position)
select
    (select id from asset_container where name = 'Zone SpringZone'),
    (select id from asset where gsfoid = win_gsfoid),
    (select id from asset where gsfoid = unity3_gsfoid),
    position
from place;

-- a container for each step, 312-329 are the next free OIDs
insert into asset_container (gsfoid, name)
select 311 + q.ordinal, ac.name || ' Step 2'
from quest as q
join asset_container as ac on ac.id = q.container_id
join npc as n on n.id = q.npc_id
where n.name = 'Rune' and q.parent_id is null;

-- it is not known which quest had which cave, so in Unity 3 the six caves go in a circle
create temp table cave (number integer primary key, quest_gsfoid integer not null, scene_gsfoid integer not null);

insert into cave (number, quest_gsfoid, scene_gsfoid)
values
    (0, 4472580341774, 5800594505742), -- Scene_Treasure1.unity3d
    (1, 4474786545678, 5513950527502), -- Scene_Treasure2.unity3d
    (2, 4472375869454, 5513963110414), -- Scene_Treasure3.unity3d
    (3, 4472387403790, 5513973596174), -- Scene_Treasure4.unity3d
    (4, 4635528003598, 5516342329358), -- Scene_Treasure5.unity3d
    (5, 4635367571470, 5514035462158); -- Scene_Treasure8.unity3d

-- the quest file "Find the Treasure!", it has the place of the chest in its cave
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, position)
select
    ac.id,
    (select id from asset where gsfoid = 4472375869454), -- Unity 5, the cave 3
    (select id from asset where gsfoid = cave.quest_gsfoid), -- Unity 3
    1
from asset_container as ac
join cave on cave.number = (ac.gsfoid - 312) % 6
where ac.gsfoid between 312 and 329;

-- the scene of the cave
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, position)
select
    ac.id,
    (select id from asset where gsfoid = 9455766863886), -- Unity 5, Scene_Treasure3.unity3d
    (select id from asset where gsfoid = cave.scene_gsfoid), -- Unity 3
    2
from asset_container as ac
join cave on cave.number = (ac.gsfoid - 312) % 6
where ac.gsfoid between 312 and 329;

drop table cave;

-- the steps, their ordinals 37-54 go after the first steps
insert into quest (container_id, npc_id, ordinal, parent_id, repeatable)
select sc.id, q.npc_id, q.ordinal + 36, q.id, 0
from quest as q
join npc as n on n.id = q.npc_id
join asset_container as ac on ac.id = q.container_id
join asset_container as sc on sc.name = ac.name || ' Step 2'
where n.name = 'Rune' and q.parent_id is null;

-- collect 1 chest
insert into quest_rule (quest_id, item_container_id, amount)
select q.id, (select id from asset_container where gsfoid = 289919226016121128), 1
from quest as q
join asset_container as ac on ac.id = q.container_id
where ac.gsfoid between 312 and 329;

-- +goose StatementEnd

