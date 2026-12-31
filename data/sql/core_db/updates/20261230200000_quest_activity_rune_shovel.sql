-- +goose Up
-- +goose StatementBegin

-- the path the client asks for the quest by, like Activity.Fishing.River
alter table quest add column activity text collate nocase;

update quest set activity = name where name like 'Activity.%';

-- the name of a quest is the name of its container, "Quest Bloom Job 1" becomes "Quest Find Kindling"
update asset_container set name = 'Quest ' || q.name
from quest as q
where q.container_id = asset_container.id and asset_container.name like 'Quest % Job %';

alter table quest drop column name;

-- a step for each of the 18 quests of Rune, first the containers, 294-311 are the next free OIDs
insert into asset_container (gsfoid, name)
select 293 + q.ordinal, ac.name || ' Step 1'
from quest as q
join asset_container as ac on ac.id = q.container_id
join npc as n on n.id = q.npc_id
where n.name = 'Rune';

-- the quest file with Attach_Asset = "tool29", the same for all steps
insert into asset_container_assetmap (container_id, win_asset_id, position)
select id, (select id from asset where gsfoid = 6794792402958), 1
from asset_container
where gsfoid between 294 and 311;

-- the shovel
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    id,
    (select id from asset where gsfoid = 9459196755982), -- Unity 5
    (select id from asset where gsfoid = 4363723472910), -- Unity 3
    'tool29',
    2
from asset_container
where gsfoid between 294 and 311;

-- the steps, their ordinals 19-36 go after the quests
insert into quest (container_id, npc_id, ordinal, parent_id, repeatable)
select sc.id, q.npc_id, q.ordinal + 18, q.id, 0
from quest as q
join npc as n on n.id = q.npc_id
join asset_container as ac on ac.id = q.container_id
join asset_container as sc on sc.name = ac.name || ' Step 1'
where n.name = 'Rune';

-- the rule "collect 1 treasure" moves from the quest to its step
update quest_rule set quest_id = s.id
from quest as s
join npc as n on n.id = s.npc_id
where s.parent_id = quest_rule.quest_id and n.name = 'Rune';

-- the same file can be in a container several times under different names
alter table asset_container_assetmap rename to old_assetmap;

create table asset_container_assetmap (
    [id] integer primary key not null,
    [container_id] integer not null references asset_container(id) on delete cascade,
    [win_asset_id] integer references asset(id) on delete set null,
    [osx_asset_id] integer references asset(id) on delete set null,
    [unity3_asset_id] integer references asset(id) on delete set null,
    [res_name] text collate nocase,
    [position] integer not null default 1,
    unique([container_id], [position]),
    check([win_asset_id] is not null or [unity3_asset_id] is not null)
) strict;

-- 69 is Zone SpringZone, 18 positions after Treasure_BigField_5A (57) become free
insert into asset_container_assetmap (id, container_id, win_asset_id, osx_asset_id, unity3_asset_id, res_name, position)
select
    id, container_id, win_asset_id, osx_asset_id, unity3_asset_id, res_name,
    iif(container_id = 69 and position > 57, position + 18, position)
from old_assetmap;

drop table old_assetmap;

create unique index asset_container_assetmap_asset
on asset_container_assetmap (container_id, win_asset_id, coalesce(res_name, ''));

-- the steps of Rune pick one of 19 treasure places at random, without its file the treasure is at Yepi_ufo
-- Unity 5 has one file for all of them, Unity 3 has no own file for three
with place (position, res_name, unity3_gsfoid) as (
    values
        (58, 'Treasure_BigField_5B.unity3d', 4478304518158), -- Treasure_BigField_5A
        (59, 'Treasure_BigField_5C.unity3d', 4475030863886),
        (60, 'Treasure_BigField_5D.unity3d', 4475046592526),
        (61, 'Treasure_BigField_5E.unity3d', 4475065466894),
        (62, 'Treasure_Boardwalk_5A.unity3d', 4496415522830),
        (63, 'Treasure_Boardwalk_5B.unity3d', 4480395378702),
        (64, 'Treasure_Boardwalk_5C.unity3d', 4475103215630),
        (65, 'Treasure_Botanical_4A.unity3d', 4475109507086),
        (66, 'Treasure_Botanical_5A.unity3d', 4475125235726),
        (67, 'Treasure_Botanical_5B.unity3d', 4475131527182),
        (68, 'Treasure_Botanical_5C.unity3d', 4703529205774),
        (69, 'Treasure_CircleSquare_5A.unity3d', 4475153547278),
        (70, 'Treasure_CircleSquare_5B.unity3d', 4475169275918),
        (71, 'Treasure_CircleSquare_5C.unity3d', 4478304518158), -- Treasure_BigField_5A
        (72, 'Treasure_Neighbourhood_5A.unity3d', 4478304518158), -- Treasure_BigField_5A
        (73, 'Treasure_Neighbourhood_5B.unity3d', 4493137674254),
        (74, 'Treasure_Neighbourhood_5C.unity3d', 4339339886606),
        (75, 'Treasure_Neighbourhood_5D.unity3d', 8135634845710)
)
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    69,
    (select id from asset where gsfoid = 9431970480142),
    (select id from asset where gsfoid = unity3_gsfoid),
    res_name,
    position
from place;

-- asset.res_name is the own name of the file, with .unity3d,
-- the name the client asks for is in the container when it is another one
create temp table own_name (gsfoid integer primary key, res_name text not null);

insert into own_name (gsfoid, res_name)
values
    -- these files replace missing ones
    (9431970480142, 'Treasure_Botanical_5B.unity3d'), -- Treasure_BigField_5A.unity3d
    (9450604724238, 'Hext004_Tier3.unity3d'), -- Hext004_Tier2.unity3d
    (1099511628332, 'Hext004_Tier2.unity3d'), -- Hext004_Tier1.unity3d
    (9453161152526, 'Nix_throwingRock.unity3d'), -- Angry ScubaNix_06.unity3d
    (9458093654030, 'Spawnpoints_MOB_DOCK_20.unity3d'), -- BobbinAndSinker_Shop_7.unity3d
    (9458174394382, 'Spawnpoints_MOB_PLAY_shroom.unity3d'), -- Playground_Park_10.unity3d
    (1099511628754, 'BloomGarden_Nix_7.unity3d'), -- Centersquare_NorthWest_5.unity3d
    (1099511627848, 'CSPS_Neighbourhood.unity3d'), -- HowlProp_Nix_6.unity3d
    (1099511628346, 'BigField_SouthWestCorner_7.unity3d'), -- Playground_Exterior_7.unity3d
    (1099511628485, 'NixSpawnpoints.unity3d'), -- BricksArea_Tools_10.unity3d
    -- the client asks for them by another name
    (9458681905166, 'syst009.unity3d'), -- Arrow.unity3d
    (9442130133006, 'coll018.unity3d'), -- Coll018
    (9443599187982, 'coll202.unity3d'), -- Coll202
    (9453202046990, 'NPCbloom.unity3d'), -- NPC_Bloom
    (9453210435598, 'NPCbobbinAndSinker.unity3d'), -- NPC_BobbinAndSinker
    (9453232455694, 'NPCbrick.unity3d'), -- NPC_Brick
    (9453248184334, 'NPCbusky.unity3d'), -- NPC_Busky
    (9453262864398, 'NPCcannoli.unity3d'), -- NPC_Cannoli
    (9453284884494, 'NPCCosmo.unity3d'), -- NPC_Cosmo
    (9453299564558, 'NPCDraper.unity3d'), -- NPC_Draper
    (9453316341774, 'NPCgelato.unity3d'), -- NPC_Gelato
    (9453331021838, 'NPChowl.unity3d'), -- NPC_Howl
    (9453338361870, 'NPCkarma.unity3d'), -- NPC_Karma
    (9453353041934, 'NPCnibs.unity3d'), -- NPC_Nibs
    (9453382402062, 'NPCrune.unity3d'), -- NPC_Rune
    (9453398130702, 'NPCtalia.unity3d'), -- NPC_Talia
    (9453456850958, 'NPCtwinkle.unity3d'), -- NPC_Twinkle
    (9453464190990, 'NPCyepi.unity3d'), -- NPC_Yepi
    (9460719288334, 'WateringJug_prop.unity3d'), -- tool011
    (9459196755982, 'tool029.unity3d'), -- tool29
    (9459078266894, 'theNix_ninjaSpawn.unity3d'), -- a hash name
    (9459070926862, 'theNix_clawing.unity3d'), -- a hash name
    (9292274991118, 'theNix_kicking.unity3d'), -- a hash name
    (9459092946958, 'theNix_rummaging.unity3d'), -- a hash name
    (9292289671182, 'theNix_reactSurprised001.unity3d'), -- a hash name
    (9459085606926, 'theNix_reactSurprised002.unity3d'), -- a hash name
    (9292304351246, 'theNix_reactTemperTantrum001.unity3d'), -- a hash name
    (9493537619982, 'syst009.unity3d'), -- Arrow.unity3d (macOS)
    (9595837743118, 'NPCbloom.unity3d'), -- NPC_Bloom (macOS)
    (9486451343374, 'NPCbobbinAndSinker.unity3d'), -- NPC_BobbinAndSinker (macOS)
    (9486488043534, 'NPCbrick.unity3d'), -- NPC_Brick (macOS)
    (9486512160782, 'NPCbusky.unity3d'), -- NPC_Busky (macOS)
    (9486534180878, 'NPCcannoli.unity3d'), -- NPC_Cannoli (macOS)
    (9486563541006, 'NPCCosmo.unity3d'), -- NPC_Cosmo (macOS)
    (9486592901134, 'NPCDraper.unity3d'), -- NPC_Draper (macOS)
    (9486619115534, 'NPCgelato.unity3d'), -- NPC_Gelato (macOS)
    (9486648475662, 'NPChowl.unity3d'), -- NPC_Howl (macOS)
    (9486685175822, 'NPCnibs.unity3d'), -- NPC_Nibs (macOS)
    (9486731313166, 'NPCrune.unity3d'), -- NPC_Rune (macOS)
    (9486755430414, 'NPCtalia.unity3d'), -- NPC_Talia (macOS)
    (9486821490702, 'NPCtwinkle.unity3d'), -- NPC_Twinkle (macOS)
    (9486836170766, 'NPCyepi.unity3d'), -- NPC_Yepi (macOS)
    (9493978021902, 'theNix_ninjaSpawn.unity3d'), -- a hash name (macOS)
    (9493963341838, 'theNix_clawing.unity3d'), -- a hash name (macOS)
    (9493970681870, 'theNix_kicking.unity3d'), -- a hash name (macOS)
    (9494007382030, 'theNix_rummaging.unity3d'), -- a hash name (macOS)
    (9493985361934, 'theNix_reactSurprised001.unity3d'), -- a hash name (macOS)
    (9493992701966, 'theNix_reactSurprised002.unity3d'), -- a hash name (macOS)
    (9494000041998, 'theNix_reactTemperTantrum001.unity3d'), -- a hash name (macOS)
    (8144253091854, 'NPCkarma.unity3d'), -- NPC_Karma (Unity 3)
    (8819527647246, 'NPCnibs.unity3d'), -- NPC_Nibs (Unity 3)
    (8819769868302, 'NPCrune.unity3d'), -- NPC_Rune (Unity 3)
    (8819562250254, 'NPCyepi.unity3d'); -- NPC_Yepi (Unity 3)

-- the other bundles only miss .unity3d
insert into own_name (gsfoid, res_name)
select a.gsfoid, a.res_name || '.unity3d'
from asset as a
join file_type as ft on ft.id = a.file_type_id
where ft.name like 'AssetBundle/%'
and a.res_name not like '%.unity3d'
and a.gsfoid not in (select gsfoid from own_name);

-- the client gets the same names as before
update asset_container_assetmap set res_name = a.res_name
from asset as a
join own_name as o on o.gsfoid = a.gsfoid
where asset_container_assetmap.res_name is null
and a.id in (win_asset_id, osx_asset_id, unity3_asset_id);

update asset set res_name = o.res_name
from own_name as o
where o.gsfoid = asset.gsfoid;

drop table own_name;

-- the client does not look for the movements of the Nix by name, their hash names are not needed
update asset_container_assetmap set res_name = null
where container_id = 1
and win_asset_id in (select id from asset where res_name like 'theNix\_%' escape '\');

-- the Unity 5 files have a whole NPCtheNix004 inside, it stands on top of the real Nix
update asset_container_assetmap set win_asset_id = null, osx_asset_id = null
where container_id = 1
and win_asset_id in (
    select id from asset where gsfoid in (
        9441875329038, -- clawing_Loop_comboAnim.unity3d
        9451878744078, -- kicking_Loop_comboAnim.unity3d
        9455277178894 -- rummaging_Loop_comboAnim.unity3d
    )
);

-- without a Windows file the type comes from the Unity 3 file
update asset set asset_type_id = (select id from asset_type where name = 'Nix_Animation_Unity3D')
where gsfoid in (
    4621360693262, -- clawing_Loop_comboAnim.unity3d (Unity 3)
    4621386907662, -- kicking_Loop_comboAnim.unity3d (Unity 3)
    4621393199118 -- rummaging_Loop_comboAnim.unity3d (Unity 3)
);

-- the client takes an item off by the slot inside its file, the sweaters have Jacket there and these hand items have Hands
update item_acceptable_slot set avatar_slot_id = (select id from avatar_slot where slot = 'Jacket')
where item_id in (
    select i.id
    from item as i
    join asset_container as ac on ac.id = i.container_id
    where ac.name like 'Item swtr%'
);

update item_acceptable_slot set avatar_slot_id = (select id from avatar_slot where slot = 'Hands')
where item_id in (
    select i.id
    from item as i
    join asset_container as ac on ac.id = i.container_id
    where ac.name in ('Item hand001', 'Item hand008', 'Item hand009')
);

-- the worn ones go back to the inventory, their new slot can be taken
update player_item set player_avatar_outfit_id = null, avatar_slot_id = null
where item_id in (
    select i.id
    from item as i
    join asset_container as ac on ac.id = i.container_id
    where ac.name like 'Item swtr%' or ac.name in ('Item hand001', 'Item hand008', 'Item hand009')
);

-- +goose StatementEnd

