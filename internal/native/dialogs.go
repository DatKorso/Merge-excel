package native

import (
	"github.com/ncruces/zenity"
)

// FileOpenDialog показывает нативный диалог открытия файла.
// Возвращает путь к выбранному файлу или ошибку.
// Если пользователь отменил выбор, возвращается ошибка, распознаваемая IsCancelled.
func FileOpenDialog(title string, filter string, ext string) (string, error) {
	opts := []zenity.Option{}
	if title != "" {
		opts = append(opts, zenity.Title(title))
	}
	if filter != "" && ext != "" {
		opts = append(opts, zenity.FileFilter{
			Name:     filter,
			Patterns: []string{"*." + ext},
		})
	}

	filename, err := zenity.SelectFile(opts...)
	if err != nil {
		return "", err
	}

	return filename, nil
}

// FilesOpenDialog показывает нативный диалог открытия нескольких файлов.
// Возвращает список путей к выбранным файлам или ошибку.
// Если пользователь отменил выбор, возвращается ошибка, распознаваемая IsCancelled.
func FilesOpenDialog(title string, filter string, ext string) ([]string, error) {
	// Пытаемся использовать zenity с поддержкой мультивыбора, если он доступен
	if zenity.IsAvailable() {
		opts := []zenity.Option{}
		if title != "" {
			opts = append(opts, zenity.Title(title))
		}
		if filter != "" && ext != "" {
			opts = append(opts, zenity.FileFilter{
				Name:     filter,
				Patterns: []string{"*." + ext},
			})
		}

		filenames, err := zenity.SelectFileMultiple(opts...)
		if err == nil {
			return filenames, nil
		}
		// Если мультивыбор не поддерживается, пробуем одиночный выбор
		if err != zenity.ErrUnsupported {
			return nil, err
		}

		// Падаем обратно на одиночный диалог через SelectFile
		filename, err := zenity.SelectFile(opts...)
		if err != nil {
			return nil, err
		}
		if filename == "" {
			return nil, nil
		}
		return []string{filename}, nil
	}

	// Если zenity недоступен, возвращаем ErrUnsupported
	return nil, zenity.ErrUnsupported
}

// FileSaveDialog показывает нативный диалог сохранения файла.
// Возвращает путь для сохранения или ошибку.
// Если пользователь отменил выбор, возвращается ошибка, распознаваемая IsCancelled.
func FileSaveDialog(title string, defaultName string, filter string, ext string) (string, error) {
	opts := []zenity.Option{}
	if title != "" {
		opts = append(opts, zenity.Title(title))
	}
	if filter != "" && ext != "" {
		opts = append(opts, zenity.FileFilter{
			Name:     filter,
			Patterns: []string{"*." + ext},
		})
	}
	if defaultName != "" {
		opts = append(opts, zenity.Filename(defaultName))
	}

	filename, err := zenity.SelectFileSave(opts...)
	if err != nil {
		return "", err
	}

	return filename, nil
}

// FileSaveDialogSimple упрощенная версия диалога сохранения
// без предварительного выбора директории.
func FileSaveDialogSimple(title string, filter string, ext string) (string, error) {
	return FileSaveDialog(title, "", filter, ext)
}

// IsCancelled проверяет, является ли ошибка отменой диалога пользователем.
func IsCancelled(err error) bool {
	return err == zenity.ErrCanceled
}
