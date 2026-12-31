-- +goose Up
-- +goose StatementBegin

-- "Line up the matching fish." needs 6 pictures of the Icon type, the client hangs without them
insert into asset_container_assetmap (container_id, win_asset_id, position)
select ac.id, a.id, row_number() over (order by a.id) + 1
from asset as a
join asset_container as ac on ac.name = 'Quest Fishing Lessons (2 of 5) Step 1'
where a.res_name in (
    'fish_shark.icon.png',
    'fish_red.icon.png',
    'fish_sun.icon.png',
    'fish_yellow.icon.png',
    'fish_pink.icon.png',
    'fish_wing.icon.png'
);

-- the client shows the NPC portrait only for *_delivery items, this one is *_dlvry and needs an own icon
insert into asset_container_assetmap (container_id, win_asset_id, res_name, position)
select ac.id, a.id, 'BobbinAndSinker_dlvry.icon.png', 2
from asset as a
join asset_container as ac on ac.name = 'Quest Item BobbinAndSinker_dlvry'
where a.res_name = 'NPC_BobbinAndSinker.png';

-- the client looks for the icon <Item_Asset>.icon.png in the container of the quest item,
-- these are not in the cache, so the items get a picture of the same or a similar thing
with icon (item_asset, picture_gsfoid) as (
    values
        -- the same thing
        ('crtr004', 5878020309006), -- crawly
        ('coll240_2', 8149538963470), -- fuel cell
        ('dirt_toShroom_Indirect', 3849910747150), -- pile of dirt
        ('flower_toDrum', 3716653514766), -- flower
        ('drum_toFlower', 8954728939534), -- drum
        -- a similar thing
        ('coll017', 3273304047630), -- guitar
        ('coll083', 3233265221646), -- dark purple flower
        ('coll172_cargame', 3673488883726), -- star cushion
        ('tprp015_car', 9564838690830), -- balloons
        ('AmazingTree_Grow', 3388538355726), -- tree
        ('waterExplosion', 3389253484558) -- the well the quests lead to
)
insert into asset_container_assetmap (container_id, win_asset_id, res_name, position)
select ac.id, a.id, icon.item_asset || '.icon.png', 2
from icon
join asset_container as ac on ac.name = 'Quest Item ' || icon.item_asset
join asset as a on a.gsfoid = icon.picture_gsfoid;

-- the fishing game takes the fish config only from Text, with Treenode it never starts
update asset
set asset_type_id = (select id from asset_type where name = 'Text')
where gsfoid in (
    8013068894222, -- fish005.txt, Sprite Chaser
    7551977521166, -- fish007.txt, Hammer Tooth
    7552005832718, -- fish008.txt, Pungent Leaper
    7552019464206, -- fish009.txt, Smug Snapper
    7552043581454 -- fish013.txt, Big Chooba
);

-- +goose StatementEnd

