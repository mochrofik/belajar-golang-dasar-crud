package categoryModel

import (
	"belajar-golang-crud/config"
	"belajar-golang-crud/entities"
)

func GetAll() []entities.Category {
	rows, err := config.DB.Query("SELECT * FROM categories")

	if err != nil {
		panic(err)
	}

	defer rows.Close()

	var categories []entities.Category

	for rows.Next() {
		var category entities.Category
		if err := rows.Scan(&category.CategoryId, &category.CategoryName, &category.CreatedAt, &category.UpdatedAt); err != nil {
			panic(err)
		}

		categories = append(categories, category)
	}

	return categories
}

func Create(category entities.Category) bool {
	result, err := config.DB.Exec(`
INSERT INTO categories (category_name, created_at, updated_at) VALUE (?,?,?)
`, category.CategoryName, category.CreatedAt, category.UpdatedAt)

	if err != nil {
		panic(err)
	}

	lastId, err := result.LastInsertId()

	if err != nil {
		panic(err)
	}
	return lastId > 0

}

func Detail(id int) entities.Category {

	row := config.DB.QueryRow(`SELECT category_id, category_name FROM categories WHERE category_id = ?`, id)

	var category entities.Category
	if err := row.Scan(&category.CategoryId, &category.CategoryName); err != nil {
		panic(err)
	}

	return category

}

func Update(id int, category entities.Category) bool {

	query, err := config.DB.Exec("UPDATE categories SET category_name = ?, updated_at = ? WHERE category_id = ? ", category.CategoryName, category.UpdatedAt, id)

	if err != nil {
		panic(err)
	}
	result, err := query.RowsAffected()
	if err != nil {
		panic(err)
	}

	return result > 0

}

func Delete(id int) error {

	_, err := config.DB.Exec("DELETE FROM categories WHERE category_id = ? ", id)

	return err

}
