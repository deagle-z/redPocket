package repository

import (
	"BaseGoUni/core/pojo"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

func GetAppGames(db *gorm.DB, search pojo.AppGameSearch) (result pojo.AppGameResp) {
	var list []pojo.AppGame
	query := buildAppGameSearchQuery(db.Model(&pojo.AppGame{}), search)

	query.Count(&result.Total)
	query.Order("sort asc, show_index asc, game_id desc").
		Limit(search.PageSize).
		Offset(search.PageSize * search.CurrentPage).
		Find(&list)

	result.List = list
	result.PageSize = search.PageSize
	result.CurrentPage = search.CurrentPage
	return result
}

func GetAppGameHomeList(db *gorm.DB, search pojo.AppGameSearch) (result pojo.AppGameHomeListResp) {
	var list []pojo.AppGame
	query := buildAppGameSearchQuery(db.Model(&pojo.AppGame{}), search).
		Where("COALESCE(disabled_flag, 0) = 0")

	query.Count(&result.Total)
	query.Order("sort asc, show_index asc, game_id desc").
		Limit(search.PageSize).
		Offset(search.PageSize * search.CurrentPage).
		Find(&list)

	result.List = make([]pojo.AppGameHomeItem, 0, len(list))
	for _, item := range list {
		result.List = append(result.List, buildAppGameHomeItem(item))
	}
	result.PageSize = search.PageSize
	result.CurrentPage = search.CurrentPage
	return result
}

func GetAppGameListByCategoryCode(db *gorm.DB, search pojo.AppGameSearch) pojo.AppGameHomeListResp {
	search.CategoryCode = strings.ToLower(strings.TrimSpace(search.CategoryCode))
	search.ThirdGameCategory = ""
	return GetAppGameHomeList(db, search)
}

func GetAppGameCategoryList(db *gorm.DB, search pojo.AppGameSearch) pojo.AppGameCategoryListResp {
	categories := GetAppGameThirdCategories(db, search.CategoryCode).List
	if strings.TrimSpace(search.ThirdGameCategory) == "" && len(categories) > 0 {
		search.ThirdGameCategory = categories[0]
	}

	listResp := GetAppGameHomeList(db, search)
	return pojo.AppGameCategoryListResp{
		BasePageResponse:    listResp.BasePageResponse,
		ThirdGameCategories: categories,
		ThirdGameCategory:   strings.TrimSpace(search.ThirdGameCategory),
	}
}

func buildAppGameSearchQuery(query *gorm.DB, search pojo.AppGameSearch) *gorm.DB {

	if search.DeletedFlag == nil {
		query = query.Where("COALESCE(deleted_flag, 0) = 0")
	} else {
		query = query.Where("deleted_flag = ?", *search.DeletedFlag)
	}
	if search.GameID > 0 {
		query = query.Where("game_id = ?", search.GameID)
	}
	if gameName := strings.TrimSpace(search.GameName); gameName != "" {
		query = query.Where("game_name LIKE ?", "%"+gameName+"%")
	}
	if categoryCode := strings.TrimSpace(search.CategoryCode); categoryCode != "" {
		query = query.Where("category_code = ?", categoryCode)
	}
	if search.Type != nil {
		query = query.Where("type = ?", *search.Type)
	}
	if search.ParentID != nil {
		query = query.Where("parent_id = ?", *search.ParentID)
	}
	if platformCode := strings.TrimSpace(search.PlatformCode); platformCode != "" {
		query = query.Where("platform_code = ?", platformCode)
	}
	if thirdGameID := strings.TrimSpace(search.ThirdGameID); thirdGameID != "" {
		query = query.Where("third_game_id = ?", thirdGameID)
	}
	if thirdGameName := strings.TrimSpace(search.ThirdGameName); thirdGameName != "" {
		query = query.Where("third_game_name LIKE ?", "%"+thirdGameName+"%")
	}
	if thirdGameCategory := strings.TrimSpace(search.ThirdGameCategory); thirdGameCategory != "" {
		query = query.Where("third_game_category = ?", thirdGameCategory)
	}
	if search.TenantID != nil {
		query = query.Where("tenant_id = ?", *search.TenantID)
	}
	if search.Hot != nil {
		query = query.Where("hot = ?", *search.Hot)
	}
	if search.HomeShow != nil {
		query = query.Where("home_show = ?", *search.HomeShow)
	}
	if search.DisabledFlag != nil {
		query = query.Where("disabled_flag = ?", *search.DisabledFlag)
	}
	return query
}

func GetAppGameThirdCategories(db *gorm.DB, categoryCode string) pojo.AppGameThirdCategoryResp {
	var list []string
	query := db.Model(&pojo.AppGame{}).
		Where("COALESCE(deleted_flag, 0) = 0").
		Where("COALESCE(disabled_flag, 0) = 0").
		Where("third_game_category IS NOT NULL").
		Where("TRIM(third_game_category) <> ''")
	if categoryCode = strings.TrimSpace(categoryCode); categoryCode != "" {
		query = query.Where("category_code = ?", categoryCode)
	}
	query.Distinct("third_game_category").
		Order("third_game_category asc").
		Pluck("third_game_category", &list)
	return pojo.AppGameThirdCategoryResp{List: list}
}

func GetAppGameByID(db *gorm.DB, gameID int64) (pojo.AppGame, error) {
	var entity pojo.AppGame
	err := db.Where("game_id = ? AND COALESCE(deleted_flag, 0) = 0", gameID).First(&entity).Error
	if err != nil {
		return pojo.AppGame{}, err
	}
	return entity, nil
}

func GetEnabledAppGameByID(db *gorm.DB, gameID int64) (pojo.AppGame, error) {
	var entity pojo.AppGame
	err := db.Where("game_id = ? AND COALESCE(deleted_flag, 0) = 0 AND COALESCE(disabled_flag, 0) = 0", gameID).First(&entity).Error
	if err != nil {
		return pojo.AppGame{}, err
	}
	return entity, nil
}

func GetHomeAppGamesGrouped(db *gorm.DB) pojo.AppGameHomeResp {
	var games []pojo.AppGame
	var hotGames []pojo.AppGame
	db.Model(&pojo.AppGame{}).
		Where("COALESCE(deleted_flag, 0) = 0").
		Where("COALESCE(disabled_flag, 0) = 0").
		Where("COALESCE(home_show, 0) = 1").
		Order("category_code asc, type asc, sort asc, show_index asc, game_id desc").
		Find(&games)
	db.Model(&pojo.AppGame{}).
		Where("COALESCE(deleted_flag, 0) = 0").
		Where("COALESCE(disabled_flag, 0) = 0").
		Where("COALESCE(hot, 0) = 1").
		Order("sort asc, show_index asc, game_id desc").
		Find(&hotGames)

	result := pojo.AppGameHomeResp{
		"hot": make([]pojo.AppGameHomeItem, 0),
	}
	for _, item := range hotGames {
		result["hot"] = append(result["hot"], buildAppGameHomeItem(item))
	}
	for _, item := range games {
		homeItem := buildAppGameHomeItem(item)
		categoryCode := strings.TrimSpace(valueString(item.CategoryCode))
		if categoryCode == "" && item.Type != nil {
			categoryCode = fmt.Sprintf("type_%d", *item.Type)
		}
		if categoryCode == "" {
			categoryCode = "default"
		}
		if _, exists := result[categoryCode]; !exists {
			result[categoryCode] = make([]pojo.AppGameHomeItem, 0)
		}
		result[categoryCode] = append(result[categoryCode], homeItem)
	}
	return result
}

func buildAppGameHomeItem(item pojo.AppGame) pojo.AppGameHomeItem {
	return pojo.AppGameHomeItem{
		GameID:          item.GameID,
		GameName:        valueString(item.GameName),
		CategoryCode:    valueString(item.CategoryCode),
		Type:            item.Type,
		Manufacturer:    valueString(item.ThirdGameCategory),
		GameIcon:        valueString(item.GameIcon),
		HorizontalImage: valueString(item.HorizontalImage),
		Sort:            valueInt(item.Sort),
		ShowIndex:       valueInt(item.ShowIndex),
	}
}

func SetAppGame(db *gorm.DB, req pojo.AppGameSet) (pojo.AppGame, error) {
	now := time.Now()
	var entity pojo.AppGame
	if req.GameID > 0 {
		if err := db.Where("game_id = ? AND COALESCE(deleted_flag, 0) = 0", req.GameID).First(&entity).Error; err != nil {
			return pojo.AppGame{}, err
		}
		_ = copier.Copy(&entity, &req)
		entity.UpdateTime = &now
		return entity, db.Save(&entity).Error
	}

	_ = copier.Copy(&entity, &req)
	entity.CreateTime = &now
	entity.UpdateTime = &now
	return entity, db.Create(&entity).Error
}

func valueString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func valueInt(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func UpsertAppGameByThirdID(db *gorm.DB, req pojo.AppGameSet) (created bool, err error) {
	if req.PlatformCode == nil {
		return false, errors.New("platform_code_required")
	}
	if req.ThirdGameID == nil {
		return false, errors.New("third_game_id_required")
	}
	platformCode := strings.TrimSpace(*req.PlatformCode)
	thirdGameID := strings.TrimSpace(*req.ThirdGameID)
	if platformCode == "" {
		return false, errors.New("platform_code_required")
	}
	if thirdGameID == "" {
		return false, errors.New("third_game_id_required")
	}

	now := time.Now()

	var entity pojo.AppGame
	err = db.Where("platform_code = ? AND third_game_id = ?", platformCode, thirdGameID).First(&entity).Error
	if err == nil {
		return false, nil
	}
	if err != gorm.ErrRecordNotFound {
		return false, err
	}

	hot := 0
	homeShow := 0
	disabledFlag := 0
	deletedFlag := 0
	_ = copier.Copy(&entity, &req)
	entity.GameID = 0
	entity.PlatformCode = &platformCode
	entity.ThirdGameID = &thirdGameID
	if entity.Hot == nil {
		entity.Hot = &hot
	}
	if entity.HomeShow == nil {
		entity.HomeShow = &homeShow
	}
	if entity.DisabledFlag == nil {
		entity.DisabledFlag = &disabledFlag
	}
	entity.DeletedFlag = &deletedFlag
	entity.CreateTime = &now
	entity.UpdateTime = &now
	return true, db.Create(&entity).Error
}

// UpsertGSCAppGame creates missing GSC games and compares/updates image URLs
// (horizontal_image, game_icon) on existing records without overwriting admin-owned fields.
func UpsertGSCAppGame(db *gorm.DB, req pojo.AppGameSet) (created bool, updated bool, err error) {
	if req.PlatformCode == nil {
		return false, false, errors.New("platform_code_required")
	}
	if req.ThirdGameID == nil {
		return false, false, errors.New("third_game_id_required")
	}
	platformCode := strings.ToLower(strings.TrimSpace(*req.PlatformCode))
	thirdGameID := strings.TrimSpace(*req.ThirdGameID)
	if platformCode == "" {
		return false, false, errors.New("platform_code_required")
	}
	if thirdGameID == "" {
		return false, false, errors.New("third_game_id_required")
	}

	var entity pojo.AppGame
	err = db.Where("LOWER(platform_code) = ? AND third_game_id = ?", platformCode, thirdGameID).First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		req.PlatformCode = &platformCode
		req.ThirdGameID = &thirdGameID
		created, err = UpsertAppGameByThirdID(db, req)
		return created, false, err
	}
	if err != nil {
		return false, false, err
	}

	updates := map[string]any{}
	if newHorizontalImage := strings.TrimSpace(valueString(req.HorizontalImage)); newHorizontalImage != "" &&
		strings.TrimSpace(valueString(entity.HorizontalImage)) != newHorizontalImage {
		updates["horizontal_image"] = newHorizontalImage
	}
	if newGameIcon := strings.TrimSpace(valueString(req.GameIcon)); newGameIcon != "" &&
		strings.TrimSpace(valueString(entity.GameIcon)) != newGameIcon {
		updates["game_icon"] = newGameIcon
	}
	if len(updates) == 0 {
		return false, false, nil
	}

	updates["update_time"] = time.Now()
	if err := db.Model(&pojo.AppGame{}).Where("game_id = ?", entity.GameID).Updates(updates).Error; err != nil {
		return false, false, err
	}
	return false, true, nil
}

// UpsertGGRAppGame identifies GGR games by provider and game code because game
// codes are not guaranteed to be unique across providers. Remote-owned fields
// are refreshed while admin-owned display fields remain untouched.
func UpsertGGRAppGame(db *gorm.DB, req pojo.AppGameSet) (created bool, updated bool, err error) {
	if req.PlatformCode == nil || !strings.EqualFold(strings.TrimSpace(*req.PlatformCode), "ggr") {
		return false, false, errors.New("ggr platform_code_required")
	}
	if req.ThirdGameCategory == nil || strings.TrimSpace(*req.ThirdGameCategory) == "" {
		return false, false, errors.New("ggr provider_code_required")
	}
	if req.ThirdGameID == nil {
		return false, false, errors.New("ggr game_code_required")
	}
	if req.GameName == nil || req.CategoryCode == nil || req.Type == nil || req.ThirdGameName == nil ||
		req.HorizontalImage == nil || req.GameIcon == nil || req.DisabledFlag == nil {
		return false, false, errors.New("ggr remote game fields are incomplete")
	}
	if strings.TrimSpace(*req.ThirdGameID) == "" && *req.DisabledFlag != 1 {
		return false, false, errors.New("ggr empty game_code must be disabled")
	}

	platformCode := strings.ToLower(strings.TrimSpace(*req.PlatformCode))
	providerCode := strings.ToUpper(strings.TrimSpace(*req.ThirdGameCategory))
	thirdGameID := strings.TrimSpace(*req.ThirdGameID)

	var entity pojo.AppGame
	err = db.Where(
		"LOWER(platform_code) = ? AND UPPER(third_game_category) = ? AND BINARY third_game_id = BINARY ?",
		platformCode,
		providerCode,
		thirdGameID,
	).First(&entity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		req.PlatformCode = &platformCode
		req.ThirdGameCategory = &providerCode
		created, err = UpsertAppGameByThirdIDAndCategory(db, req)
		return created, false, err
	}
	if err != nil {
		return false, false, err
	}

	updates := map[string]any{
		"game_name":           *req.GameName,
		"category_code":       strings.ToLower(strings.TrimSpace(*req.CategoryCode)),
		"type":                *req.Type,
		"platform_code":       platformCode,
		"third_game_id":       thirdGameID,
		"third_game_name":     *req.ThirdGameName,
		"third_game_category": providerCode,
		"horizontal_image":    *req.HorizontalImage,
		"game_icon":           *req.GameIcon,
		"disabled_flag":       *req.DisabledFlag,
	}
	changed := valueString(entity.GameName) != *req.GameName ||
		strings.ToLower(strings.TrimSpace(valueString(entity.CategoryCode))) != updates["category_code"] ||
		entity.Type == nil || *entity.Type != *req.Type ||
		strings.ToLower(strings.TrimSpace(valueString(entity.PlatformCode))) != platformCode ||
		valueString(entity.ThirdGameID) != thirdGameID ||
		valueString(entity.ThirdGameName) != *req.ThirdGameName ||
		strings.ToUpper(strings.TrimSpace(valueString(entity.ThirdGameCategory))) != providerCode ||
		valueString(entity.HorizontalImage) != *req.HorizontalImage ||
		valueString(entity.GameIcon) != *req.GameIcon ||
		entity.DisabledFlag == nil || *entity.DisabledFlag != *req.DisabledFlag
	if !changed {
		return false, false, nil
	}
	updates["update_time"] = time.Now()
	if err := db.Model(&pojo.AppGame{}).Where("game_id = ?", entity.GameID).Updates(updates).Error; err != nil {
		return false, false, err
	}
	return false, true, nil
}

func UpsertAppGameByThirdIDAndCategory(db *gorm.DB, req pojo.AppGameSet) (created bool, err error) {
	platformCode := strings.TrimSpace(*req.PlatformCode)
	providerCode := strings.TrimSpace(*req.ThirdGameCategory)
	thirdGameID := strings.TrimSpace(*req.ThirdGameID)

	var entity pojo.AppGame
	err = db.Where(
		"platform_code = ? AND third_game_category = ? AND BINARY third_game_id = BINARY ?",
		platformCode,
		providerCode,
		thirdGameID,
	).First(&entity).Error
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}

	now := time.Now()
	hot := 0
	homeShow := 0
	disabledFlag := 0
	deletedFlag := 0
	_ = copier.Copy(&entity, &req)
	entity.GameID = 0
	entity.PlatformCode = &platformCode
	entity.ThirdGameCategory = &providerCode
	entity.ThirdGameID = &thirdGameID
	if entity.Hot == nil {
		entity.Hot = &hot
	}
	if entity.HomeShow == nil {
		entity.HomeShow = &homeShow
	}
	if entity.DisabledFlag == nil {
		entity.DisabledFlag = &disabledFlag
	}
	entity.DeletedFlag = &deletedFlag
	entity.CreateTime = &now
	entity.UpdateTime = &now
	return true, db.Create(&entity).Error
}

func DisableMissingGGRAppGames(db *gorm.DB, seen map[string]struct{}) (int, error) {
	var games []pojo.AppGame
	if err := db.Model(&pojo.AppGame{}).
		Where("LOWER(platform_code) = ? AND COALESCE(deleted_flag, 0) = 0", "ggr").
		Find(&games).Error; err != nil {
		return 0, err
	}

	updated := 0
	for _, item := range games {
		key := GGRAppGameKey(valueString(item.ThirdGameCategory), valueString(item.ThirdGameID))
		if _, exists := seen[key]; exists {
			continue
		}
		if item.DisabledFlag != nil && *item.DisabledFlag == 1 {
			continue
		}
		if err := db.Model(&pojo.AppGame{}).
			Where("game_id = ?", item.GameID).
			Updates(map[string]any{"disabled_flag": 1, "update_time": time.Now()}).Error; err != nil {
			return updated, err
		}
		updated++
	}
	return updated, nil
}

func GGRAppGameKey(providerCode string, gameCode string) string {
	return strings.ToUpper(strings.TrimSpace(providerCode)) + "\x00" + strings.TrimSpace(gameCode)
}

func DelAppGame(db *gorm.DB, gameID int64) (string, error) {
	now := time.Now()
	result := db.Model(&pojo.AppGame{}).
		Where("game_id = ?", gameID).
		Updates(map[string]any{
			"deleted_flag": 1,
			"update_time":  now,
		})
	if result.Error != nil {
		return "", result.Error
	}
	if result.RowsAffected == 0 {
		return "", errors.New("record_not_found_delete")
	}
	return "success", nil
}
