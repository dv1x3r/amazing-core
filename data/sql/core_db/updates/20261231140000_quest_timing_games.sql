-- +goose Up
-- +goose StatementBegin

-- the slider of the BarMatch (timing) game is the picture of the Icon type from the quest container,
-- none of these quests had it and the slider was invisible

-- these pictures had no names and no quest used them, the names are ours,
-- the scoop of Icing on the Cupcake and the mallet of Meet Busky (6 of 21) are a guess
update asset
set asset_type_id = (select id from asset_type where name = 'Icon'),
    res_name = case gsfoid
        when 5951631392782 then 'batter_cup.icon.png'
        when 4115896729614 then 'ice_cream_scoop.icon.png'
        when 4200603844622 then 'mallet.icon.png'
        when 5239295967246 then 'pencil.icon.png'
        when 5658534477838 then 'crane_hook.icon.png'
    end
where gsfoid in (5951631392782, 4115896729614, 4200603844622, 5239295967246, 5658534477838);

-- the drumstick is also the icon of a quest item, the client finds that one by the name and not by the type
update asset
set asset_type_id = (select id from asset_type where name = 'Icon')
where gsfoid = 3891547602958; -- buskyDrumStick_eggdrop.icon.png

-- the quest file of Meet Gelato (8 of 21) asks for MicroTiming002, its picture is missing and the game has no window,
-- The Perfect Scoop and Taking Orders ask for the same one and use time002_layout.txt
insert into asset_container_assetmap (container_id, win_asset_id, position)
values (
    (select id from asset_container where name = 'Quest Meet Gelato (8 of 21)'),
    (select id from asset where gsfoid = 3891461619726), -- time002_layout.txt
    2
);

with slider (container_name, asset_gsfoid) as (
    values
        ('Quest Cannoli''s Cafe! (5 of 8) Step 1', 5951631392782), -- batter_cup.icon.png
        ('Quest Icing on the Cupcake', 4115896729614), -- ice_cream_scoop.icon.png
        ('Quest The Perfect Scoop', 4115896729614), -- ice_cream_scoop.icon.png
        ('Quest Taking Orders', 4115896729614), -- ice_cream_scoop.icon.png
        ('Quest Meet Busky (6 of 21) Step 1', 4200603844622), -- mallet.icon.png
        ('Quest Meet Busky (21 of 21)', 3891547602958), -- buskyDrumStick_eggdrop.icon.png
        ('Quest You Got Rhythm', 3891547602958), -- buskyDrumStick_eggdrop.icon.png
        ('Quest Meet Draper (11 of 16) Step 1', 5239295967246), -- pencil.icon.png
        ('Quest Brick Gets Brave (1 of 5) Step 1', 5658534477838), -- crane_hook.icon.png
        ('Quest Meet Gelato (8 of 21)', 3801864994830) -- fruit_grapes.icon.png, looks like the sparkleberry of this quest
)
insert into asset_container_assetmap (container_id, win_asset_id, position)
select
    (select id from asset_container where name = container_name),
    (select id from asset where gsfoid = asset_gsfoid),
    3
from slider;

-- UFO Sighting (2 of 6) of Cosmo: find the sparks near the ship and fix it in the BarMatch (timing) game

-- the quest, its step and the sparks, the OID of the sparks is in the quest file
insert into asset_container (gsfoid, name)
values
    (330, 'Quest UFO Sighting (2 of 6)'),
    (331, 'Quest UFO Sighting (2 of 6) Step 1'),
    (289919226017729186, 'Quest Item Cosmo_ship');

-- the original window of the game, the files had no names and the client finds them by the name
update asset set res_name = 'time037_texture.png' where gsfoid = 6069057224718;
update asset set res_name = 'time037_texture.txt' where gsfoid = 6071019110414;
update asset
set res_name = 'time037_layout.txt',
    asset_type_id = (select id from asset_type where name = 'Game_Layout')
where gsfoid = 6072679006222;

-- the original slider, the game takes the picture of the Icon type,
-- it is also the inventory icon of the Space Tool item, but no player can get that item
update asset
set asset_type_id = (select id from asset_type where name = 'Icon')
where gsfoid = 8160307838990; -- propSpaceTool.png

with file (container_gsfoid, win_gsfoid, unity3_gsfoid, res_name, position) as (
    values
        (330, 6349691813902, null, null, 1), -- the quest file
        (331, 8156777283598, null, null, 1), -- the quest file
        (331, 6072679006222, null, null, 2), -- time037_layout.txt
        (331, 8160307838990, null, null, 3), -- propSpaceTool.png
        (331, 9454767570958, 6043548516366, 'propSpaceTool', 4), -- propSpaceTool.unity3d
        (289919226017729186, 9444125573134, 6064342827022, 'Cosmo_ship', 1) -- Cosmo_ship.unity3d
)
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    (select id from asset_container where gsfoid = container_gsfoid),
    (select id from asset where gsfoid = win_gsfoid),
    (select id from asset where gsfoid = unity3_gsfoid),
    res_name,
    position
from file;

-- the pictures of the window are in the NPC container, like the ones of the other timing games,
-- the positions are unique, so they move through negative ones
update asset_container_assetmap
set position = -(position + 1)
where container_id = (select id from asset_container where name = 'NPC Cosmo') and position > 3;

update asset_container_assetmap
set position = -position
where container_id = (select id from asset_container where name = 'NPC Cosmo') and position < 0;

insert into asset_container_assetmap (container_id, win_asset_id, position)
values
    (
        (select id from asset_container where name = 'NPC Cosmo'),
        (select id from asset where gsfoid = 6071019110414), -- time037_texture.txt
        4
    ),
    (
        (select id from asset_container where name = 'NPC Cosmo'),
        (select id from asset where gsfoid = 6069057224718), -- time037_texture.png
        10
    );

-- the place of the sparks goes to Zone SpringZone after Cosmo_Area_10 (39)
update asset_container_assetmap
set position = -(position + 1)
where container_id = (select id from asset_container where name = 'Zone SpringZone') and position > 39;

update asset_container_assetmap
set position = -position
where container_id = (select id from asset_container where name = 'Zone SpringZone') and position < 0;

-- Cosmo_Ship_05 is only for Unity 3, in Unity 5 it is Cosmo_Area_10, the area around the ship
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    id,
    (select id from asset where gsfoid = 9444022812686), -- Unity 5, Cosmo_Area_10.unity3d
    (select id from asset where gsfoid = 6060063588366), -- Unity 3, Cosmo_Ship_05.unity3d
    'Cosmo_Ship_05.unity3d',
    40
from asset_container
where name = 'Zone SpringZone';

-- the quest goes after UFO Sighting (1 of 6), the ordinals are unique too
update quest
set ordinal = -(ordinal + 1)
where npc_id = (select id from npc where name = 'Cosmo') and ordinal > 1;

update quest
set ordinal = -ordinal
where npc_id = (select id from npc where name = 'Cosmo') and ordinal < 0;

-- the rewards are the same as in the other parts
insert into quest (container_id, npc_id, ordinal, xp, coins, npc_points, repeatable)
select id, (select id from npc where name = 'Cosmo'), 2, 25, 25, 25, 0
from asset_container
where gsfoid = 330;

insert into quest (container_id, npc_id, ordinal, parent_id, repeatable)
select
    id,
    (select id from npc where name = 'Cosmo'),
    8,
    (select q.id from quest as q join asset_container as ac on ac.id = q.container_id where ac.gsfoid = 330),
    0
from asset_container
where gsfoid = 331;

-- fix the ship 1 time
insert into quest_rule (quest_id, item_container_id, amount)
select q.id, (select id from asset_container where gsfoid = 289919226017729186), 1
from quest as q
join asset_container as ac on ac.id = q.container_id
where ac.gsfoid = 331;

-- +goose StatementEnd

