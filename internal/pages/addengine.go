package pages

import (
	"strings"

	"fishlauncher/internal/design"
	"fishlauncher/locales"

	"github.com/egoist/mygo/ui"
)

// AddEngineForm 是 ContentPane 中的自定义搜索引擎表单。
type AddEngineForm struct {
	name, url, err *ui.Signal[string]
	onSubmit       func(name, url string) error
	onCancel       func()
}

// NewAddEngineForm 创建表单；onSubmit 返回错误时显示在表单里，交给 app 校验
// 和保存。
func NewAddEngineForm(onSubmit func(name, url string) error, onCancel func()) *AddEngineForm {
	return &AddEngineForm{
		name:     ui.NewSignal(""),
		url:      ui.NewSignal(""),
		err:      ui.NewSignal(""),
		onSubmit: onSubmit,
		onCancel: onCancel,
	}
}

// Reset 清空表单，打开表单时调用。
func (form *AddEngineForm) Reset() {
	form.name.Set("")
	form.url.Set("")
	form.err.Set("")
}

// View 是表单：名称、搜索地址、说明和按钮。
func (form *AddEngineForm) View() ui.Element {
	return ui.Column().Style(design.AddEngine).Children(func() {
		ui.Column().Style(design.AddEngineCard).Children(func() {
			ui.Text(locales.AddEngineTitle()).Style(design.AddEngineTitle)
			ui.Text(locales.EngineName()).Style(design.AddEngineHint)
			nameInput := ui.TextInput(form.name).
				Placeholder(locales.EngineName())
			nameInput.Label(locales.EngineName())
			nameInput.Style(design.AddEngineInput)
			nameInput.AutoFocus()
			ui.Text(locales.EngineURL()).Style(design.AddEngineHint)
			urlInput := ui.TextInput(form.url).
				Placeholder(locales.EngineURL()).
				OnSubmit(form.submit)
			urlInput.Label(locales.EngineURL())
			urlInput.Style(design.AddEngineInput)
			ui.Text(locales.EngineURLHint()).Style(design.AddEngineHint)
			ui.Show(
				func() bool { return form.err.Get() != "" },
				func() { ui.Text(form.err).Style(design.AddEngineError) },
			)
			ui.Box().Style(design.AddEngineSpacer)
			ui.Row().Style(design.AddEngineActions).Children(func() {
				ui.Button(locales.Cancel()).OnClick(form.cancel)
				ui.PrimaryButton(locales.Add()).OnClick(form.submit)
			})
		})
	})
}

// submit 读取输入并交给 app；错误留在表单里，成功由 app 关闭表单。
func (form *AddEngineForm) submit() {
	if form.onSubmit == nil {
		return
	}
	err := form.onSubmit(strings.TrimSpace(form.name.Peek()), strings.TrimSpace(form.url.Peek()))
	if err != nil {
		form.err.Set(err.Error())
	}
}

func (form *AddEngineForm) cancel() {
	if form.onCancel != nil {
		form.onCancel()
	}
}
