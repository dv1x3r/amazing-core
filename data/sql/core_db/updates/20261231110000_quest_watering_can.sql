-- +goose Up
-- +goose StatementBegin

-- tool011 is the watering can, most quest files have it as the prop in the hand,
-- only The Final Challenge (3 of 3) needs it, there the player brings water to the trees
delete from asset_container_assetmap
where res_name = 'tool011'
    and container_id <> (select id from asset_container where name = 'Quest The Final Challenge (3 of 3)');

-- the player takes water from the well, the quest file has the watering can by its own name
insert into asset_container_assetmap (container_id, win_asset_id, unity3_asset_id, res_name, position)
select
    id,
    (select id from asset where gsfoid = 9460719288334), -- Unity 5
    (select id from asset where gsfoid = 3947467112462), -- Unity 3
    'WateringJug_prop',
    2
from asset_container
where name = 'Quest The Final Challenge (1 of 3)';

-- +goose StatementEnd

