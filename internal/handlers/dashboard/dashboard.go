package dashboard

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard"
)

func DashboardHandler(w http.ResponseWriter, r *http.Request) error {
    layoutData := templates.LayoutData{}
    layoutData.New("Homepage", "Hallintapaneeli", "taurudesign.com")
    layoutData.ShowCta = true

    component := dashboard.Index(&layoutData)
    return component.Render(r.Context(), w)
}
