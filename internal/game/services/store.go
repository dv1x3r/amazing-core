package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/internal/network/gsf"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types"
	"github.com/dv1x3r/amazing-core/internal/network/gsf/types/oidtype"
	"github.com/dv1x3r/w2go/w2db"
)

// WorldShopOID is WorldShopSVCS.WORLD_SHOP_STORE_ID.
var WorldShopOID = types.OID{Class: 4, Type: 72, Server: 0, Number: 2946993}

var ErrStoreItemNotFound = errors.New("store item not found")

// GetCurrencies returns the currencies, the first one is the default and the currency of every price.
func (s *Service) GetCurrencies(ctx context.Context, platform gsf.Platform) ([]types.Currency, error) {
	const op = "game.Service.GetCurrencies"

	type row struct {
		containerID  int
		statsTypeOID types.OID
	}
	currencyRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select c.container_id, st.gsfoid
			from currency as c
			join player_stats_type as st on st.id = c.stats_type_id
			order by c.id;
		`,
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.containerID, &r.statsTypeOID)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	if len(currencyRows) == 0 {
		return nil, wrap.IfErr(op, errors.New("the currency table is empty"))
	}

	currencies := make([]types.Currency, 0, len(currencyRows))
	for i, r := range currencyRows {
		container, err := s.GetAssetContainer(ctx, platform, r.containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		currencies = append(currencies, types.Currency{
			AssetContainer: container,
			StatsTypeOID:   r.statsTypeOID,
			IsDefault:      gsf.NewNullable(i == 0),
		})
	}
	return currencies, nil
}

func (s *Service) GetStoreThemes(ctx context.Context, platform gsf.Platform) ([]types.StoreTheme, error) {
	const op = "game.Service.GetStoreThemes"
	type row struct {
		containerID int
		parent      *types.OID
		ordinal     int32
	}
	themeRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: `
			select st.container_id, pc.gsfoid, st.ordinal
			from store_theme as st
			left join store_theme as p on p.id = st.parent_id
			left join asset_container as pc on pc.id = p.container_id
			order by st.id;
		`,
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.containerID, &r.parent, &r.ordinal)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	themes := make([]types.StoreTheme, 0, len(themeRows))
	for _, r := range themeRows {
		container, err := s.GetAssetContainer(ctx, platform, r.containerID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		theme := types.StoreTheme{ParentStoreThemeOID: r.parent, Ordinal: r.ordinal}
		theme.AssetContainer = container
		themes = append(themes, theme)
	}
	return themes, nil
}

// GetStoreItems returns the items of the World Shop subcategory, or the items of the NPC, the store of an NPC has its OID.
func (s *Service) GetStoreItems(ctx context.Context, platform gsf.Platform, storeOID, categoryOID types.OID) ([]types.StoreItem, error) {
	const op = "game.Service.GetStoreItems"

	currencies, err := s.GetCurrencies(ctx, platform)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	currency := currencies[0]

	type row struct {
		itemID   int
		themeOID types.OID
	}
	query := `
			select i.id, tc.gsfoid
			from npc_store_item as si
			join npc as n on n.id = si.npc_id
			join asset_container as ac on ac.id = n.container_id
			join item as i on i.id = si.item_id
			left join store_theme as st on st.id = i.store_theme_id
			left join asset_container as tc on tc.id = st.container_id
			where ac.gsfoid = ? and i.house_item_id is null
			order by i.id;
		`
	containerOID := storeOID
	if storeOID == WorldShopOID {
		query = `
			select i.id, ac.gsfoid
			from item as i
			join store_theme as st on st.id = i.store_theme_id
			join asset_container as ac on ac.id = st.container_id
			where ac.gsfoid = ? and i.house_item_id is null
			order by i.id;
		`
		containerOID = categoryOID
	}
	itemRows, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[row]{
		Query: query,
		Args:  []any{containerOID},
		Scan: func(rows *sql.Rows, r *row) error {
			return rows.Scan(&r.itemID, &r.themeOID)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	storeItems := make([]types.StoreItem, 0, len(itemRows))
	for _, r := range itemRows {
		item, err := s.GetItem(ctx, platform, r.itemID)
		if errors.Is(err, ErrNoAssetFile) {
			continue
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		storeItem := types.StoreItem{
			ObjectOID:     item.OID,
			StoreOID:      storeOID,
			Quantity:      -1, // GSFStoreItem.UNLIMITED
			PurchaseLimit: -1,
			Price:         0,
			CurrencyOID:   currency.OID,
			Item:          item,
			Currency:      currency,
		}
		// The client buys a product by its OID, it is the item OID as every item is sold once.
		storeItem.OID = item.OID
		storeItem.AssetMap = types.AssetMap{}
		storeItem.AssetPackages = []types.AssetPackage{}
		// The client undresses the preview when the subcategory of the product changes.
		storeItem.StoreTheme.OID = r.themeOID
		storeItems = append(storeItems, storeItem)
	}
	return storeItems, nil
}

func (s *Service) BuyStoreItems(ctx context.Context, platform gsf.Platform, playerOID types.OID, storeItems []types.StoreItem) ([]types.PlayerItem, []types.PlayerMaze, error) {
	const op = "game.Service.BuyStoreItems"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var playerID int
	err = tx.QueryRowContext(ctx, `select id from player where gsfoid = ?;`, playerOID).Scan(&playerID)
	if err != nil {
		return nil, nil, wrap.IfErr(op, err)
	}

	type house struct {
		mazeOID     types.OID
		houseOID    types.OID
		containerID int
	}
	var itemIDs []int
	var playerItemOIDs []types.OID
	var houses []house
	for _, storeItem := range storeItems {
		var playerItemID, itemID int
		var playerItemOID types.OID
		err := tx.QueryRowContext(ctx, `
				insert into player_item (gsfoid, player_id, item_id, quantity)
				select (select coalesce(max(gsfoid), 0) + 1 from player_item), ?, i.id, 1
				from item as i
				join asset_container as ac on ac.id = i.container_id
				where ac.gsfoid = ?
				returning id, item_id, gsfoid;
			`, playerID, storeItem.ObjectOID).Scan(&playerItemID, &itemID, &playerItemOID)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, wrap.IfErr(op, fmt.Errorf("item %v: %w", storeItem.ObjectOID, ErrStoreItemNotFound))
		}
		if err != nil {
			return nil, nil, wrap.IfErr(op, err)
		}
		itemIDs = append(itemIDs, itemID)
		playerItemOIDs = append(playerItemOIDs, playerItemOID)

		// A house gets its interior maze, the door of the house leads to the maze with the house as parent.
		h := house{houseOID: playerItemOID}
		err = tx.QueryRowContext(ctx, `
				insert into player_maze (gsfoid, player_id, player_item_id, container_id)
				select (
					select coalesce(max(pm.gsfoid) + 1, t.min_oid)
					from oid_type as t
					left join player_maze as pm on pm.gsfoid between t.min_oid and t.max_oid
					where t.id = ?
				), pi.player_id, pi.id, i.interior_container_id
				from player_item as pi
				join item as i on i.id = pi.item_id
				where pi.id = ? and i.interior_container_id is not null
				returning gsfoid, container_id;
			`, oidtype.PLAYER_MAZE, playerItemID).Scan(&h.mazeOID, &h.containerID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, nil, wrap.IfErr(op, err)
		}
		houses = append(houses, h)
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, wrap.IfErr(op, err)
	}

	playerItems := make([]types.PlayerItem, 0, len(itemIDs))
	for i, itemID := range itemIDs {
		item, err := s.GetItem(ctx, platform, itemID)
		if err != nil {
			return nil, nil, wrap.IfErr(op, err)
		}
		playerItems = append(playerItems, types.PlayerItem{
			OID:       playerItemOIDs[i],
			Item:      item,
			PlayerOID: playerOID,
			Quantity:  1,
		})
	}

	mazes := make([]types.PlayerMaze, 0, len(houses))
	for _, h := range houses {
		theme, err := s.GetAssetContainer(ctx, platform, h.containerID)
		if err != nil {
			return nil, nil, wrap.IfErr(op, err)
		}
		mazes = append(mazes, types.PlayerMaze{
			OID:        h.mazeOID,
			Name:       houseMazeName,
			PlayerOID:  playerOID,
			MazePieces: []types.PlayerMazePiece{},
			HomeTheme:  theme,
			ParentOID:  h.houseOID,
		})
	}
	return playerItems, mazes, nil
}

func (s *Service) GetBuybackItem(ctx context.Context, platform gsf.Platform, itemOID types.OID) (*types.StoreItem, error) {
	const op = "game.Service.GetBuybackItem"

	var itemID int
	err := s.store.DB().QueryRowContext(ctx, `
			select i.id
			from item as i
			join asset_container as ac on ac.id = i.container_id
			where ac.gsfoid = ?;
		`, itemOID).Scan(&itemID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	currencies, err := s.GetCurrencies(ctx, platform)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	item, err := s.GetItem(ctx, platform, itemID)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	storeItem := &types.StoreItem{
		ObjectOID:     item.OID,
		StoreOID:      WorldShopOID,
		Quantity:      -1, // GSFStoreItem.UNLIMITED
		PurchaseLimit: -1,
		Price:         0,
		CurrencyOID:   currencies[0].OID,
		IsBuyBack:     true,
		Item:          item,
		Currency:      currencies[0],
	}
	storeItem.OID = item.OID
	storeItem.AssetMap = types.AssetMap{}
	storeItem.AssetPackages = []types.AssetPackage{}
	return storeItem, nil
}

func (s *Service) SellStoreItems(ctx context.Context, platform gsf.Platform, playerOID types.OID, storeItems []types.StoreItem) ([]types.PlayerItem, error) {
	const op = "game.Service.SellStoreItems"

	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	defer tx.Rollback()

	var itemIDs []int
	var playerItemOIDs []types.OID
	for _, storeItem := range storeItems {
		var playerItemID, itemID int
		var playerItemOID types.OID
		var quantity int64
		// The client sends only the kind of the item. The least valuable one of the player is sold:
		// not worn, with the fewest attached items, with an empty interior, the newest.
		err := tx.QueryRowContext(ctx, `
				select pi.id, pi.gsfoid, pi.item_id, pi.quantity
				from player_item as pi
				join player as pl on pl.id = pi.player_id
				join item as i on i.id = pi.item_id
				join asset_container as ac on ac.id = i.container_id
				where pl.gsfoid = ? and ac.gsfoid = ? and pi.player_maze_id is null and pi.parent_player_item_id is null
				order by
					pi.player_avatar_outfit_id is not null,
					(select count(*) from player_item where parent_player_item_id = pi.id),
					pi.id in (
						select pm.player_item_id
						from player_maze as pm
						join player_item as placed on placed.player_maze_id = pm.id
					),
					pi.id desc
				limit 1;
			`, playerOID, storeItem.ObjectOID).Scan(&playerItemID, &playerItemOID, &itemID, &quantity)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, wrap.IfErr(op, fmt.Errorf("item %v: %w", storeItem.ObjectOID, ErrStoreItemNotFound))
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		if quantity > 1 {
			_, err = tx.ExecContext(ctx, "update player_item set quantity = quantity - 1 where id = ?;", playerItemID)
		} else {
			// The client sells the upgrades itself only after it has loaded the house.
			_, err = tx.ExecContext(ctx, `
				delete from player_item
				where parent_player_item_id = ? and item_id in (select id from item where house_item_id = ?);
			`, playerItemID, itemID)
			if err != nil {
				return nil, wrap.IfErr(op, err)
			}
			_, err = tx.ExecContext(ctx, "delete from player_item where id = ?;", playerItemID)
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		itemIDs = append(itemIDs, itemID)
		playerItemOIDs = append(playerItemOIDs, playerItemOID)
	}

	if err := tx.Commit(); err != nil {
		return nil, wrap.IfErr(op, err)
	}

	playerItems := make([]types.PlayerItem, 0, len(itemIDs))
	for i, itemID := range itemIDs {
		item, err := s.GetItem(ctx, platform, itemID)
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		playerItems = append(playerItems, types.PlayerItem{
			OID:       playerItemOIDs[i],
			Item:      item,
			PlayerOID: playerOID,
			Quantity:  1,
		})
	}
	return playerItems, nil
}

func (s *Service) GetHouseUpgrades(ctx context.Context, platform gsf.Platform, playerOID, houseOID types.OID) ([]types.StoreItem, error) {
	const op = "game.Service.GetHouseUpgrades"

	currencies, err := s.GetCurrencies(ctx, platform)
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}
	currency := currencies[0]

	itemIDs, err := w2db.SelectContext(ctx, s.store.DB(), w2db.SelectOptions[int]{
		Query: `
			select u.id
			from player_item as h
			join player as pl on pl.id = h.player_id
			join item as u on u.house_item_id = h.item_id
			left join player_item as attached on attached.parent_player_item_id = h.id and attached.item_id = u.id
			where h.gsfoid = ? and pl.gsfoid = ? and attached.id is null
			order by u.house_stage;
		`,
		Args: []any{houseOID, playerOID},
		Scan: func(rows *sql.Rows, itemID *int) error {
			return rows.Scan(itemID)
		},
	})
	if err != nil {
		return nil, wrap.IfErr(op, err)
	}

	storeItems := make([]types.StoreItem, 0, len(itemIDs))
	for _, itemID := range itemIDs {
		item, err := s.GetItem(ctx, platform, itemID)
		if errors.Is(err, ErrNoAssetFile) {
			continue
		}
		if err != nil {
			return nil, wrap.IfErr(op, err)
		}
		storeItem := types.StoreItem{
			ObjectOID:     item.OID,
			StoreOID:      houseOID,
			Quantity:      -1, // GSFStoreItem.UNLIMITED
			PurchaseLimit: -1,
			Price:         0,
			CurrencyOID:   currency.OID,
			Item:          item,
			Currency:      currency,
		}
		storeItem.OID = item.OID
		storeItem.AssetMap = types.AssetMap{}
		storeItem.AssetPackages = []types.AssetPackage{}
		storeItems = append(storeItems, storeItem)
	}
	return storeItems, nil
}
