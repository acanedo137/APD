package forms

import (
	"testing"

	"code.cdso.army.mil/ai2c/armypubs/app/internal/models"
)

func TestFormProductsDisableLocalProductWithoutBlobKey(t *testing.T) {
	products := formProducts(models.Form{ID: "da-form-1", Products: []models.Product{{
		ID: "pdf", Format: "PDF", URL: "/pub/eforms/DR_a/form.pdf", Available: true,
	}}})
	product := products[0]
	if product.Available || product.URL != "" {
		t.Errorf("product = %+v, want unavailable without fallback URL", product)
	}
}
