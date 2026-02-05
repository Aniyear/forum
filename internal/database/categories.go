package database

import (
	"forum/internal/models"
)

func GetAllCategories() ([]models.Category, error) {
	rows, err := DB.Query("select * from categories order by name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err = rows.Scan(&category.ID, &category.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
