package pages

import (
	"strings"

	"fishlauncher/internal/design"
	"fishlauncher/locales"

	"github.com/egoist/mygo/ui"
)

// AddBookmarkForm 是 ContentPane 中的添加书签表单。
type AddBookmarkForm struct {
	name, address, err *ui.Signal[string]
	onSubmit           func(name, address string) error
	onCancel           func()
}

// NewAddBookmarkForm 创建表单；onSubmit 返回错误时显示在表单里，交给 app
// 校验和保存。
func NewAddBookmarkForm(onSubmit func(name, address string) error, onCancel func()) *AddBookmarkForm {
	return &AddBookmarkForm{
		name:     ui.NewSignal(""),
		address:  ui.NewSignal(""),
		err:      ui.NewSignal(""),
		onSubmit: onSubmit,
		onCancel: onCancel,
	}
}

// Reset 清空表单，打开表单时调用。
func (form *AddBookmarkForm) Reset() {
	form.name.Set("")
	form.address.Set("")
	form.err.Set("")
}

// View 是表单：名称、地址、说明和按钮。
func (form *AddBookmarkForm) View() ui.Element {
	return ui.Column().Style(design.Form).Children(func() {
		ui.Column().Style(design.FormBody).Children(func() {
			ui.Text(locales.AddBookmark()).Style(design.FormTitle)
			ui.Text(locales.BookmarkName()).Style(design.FormHint)
			nameInput := ui.TextInput(form.name).
				Placeholder(locales.BookmarkName())
			nameInput.Label(locales.BookmarkName())
			nameInput.Style(design.FormInput)
			nameInput.AutoFocus()
			ui.Text(locales.BookmarkAddress()).Style(design.FormHint)
			addressInput := ui.TextInput(form.address).
				Placeholder(locales.BookmarkAddress()).
				OnSubmit(form.submit)
			addressInput.Label(locales.BookmarkAddress())
			addressInput.Style(design.FormInput)
			ui.Text(locales.BookmarkAddressHint()).Style(design.FormHint)
			ui.Show(
				func() bool { return form.err.Get() != "" },
				func() { ui.Text(form.err).Style(design.FormError) },
			)
			ui.Box().Style(design.FormSpacer)
			ui.Row().Style(design.FormActions).Children(func() {
				ui.Button(locales.Cancel()).OnClick(form.cancel)
				ui.PrimaryButton(locales.Add()).OnClick(form.submit)
			})
		})
	})
}

// submit 读取输入并交给 app；错误留在表单里，成功由 app 关闭表单。
func (form *AddBookmarkForm) submit() {
	if form.onSubmit == nil {
		return
	}
	err := form.onSubmit(strings.TrimSpace(form.name.Peek()), strings.TrimSpace(form.address.Peek()))
	if err != nil {
		form.err.Set(err.Error())
	}
}

func (form *AddBookmarkForm) cancel() {
	if form.onCancel != nil {
		form.onCancel()
	}
}
