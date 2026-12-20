package collections

import (
	"fmt"

	"github.com/pocketbase/pocketbase/core"
)

func ConfigureUserCollection(app core.App) error {
	collection, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		return fmt.Errorf("find users collection: %w", err)
	}

	collection.ListRule = nil
	collection.ViewRule = nil
	collection.CreateRule = nil
	collection.UpdateRule = nil
	collection.DeleteRule = nil
	collection.AuthRule = nil
	collection.ManageRule = nil

	if collection.Fields.GetByName("bio") == nil {
		collection.Fields.Add(
			&core.TextField{
				Name: "bio",
				Max:  100,
			},
		)
	}

	if err := app.Save(collection); err != nil {
		return fmt.Errorf("configure users collection: %w", err)
	}

	return nil
}
