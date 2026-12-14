import type { Editor } from '@tiptap/react'
import type { ChangeEvent, RefObject } from 'react'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { CheckboxField } from '@/components/molecules/checkbox-field'
import { Dialog } from '@/components/molecules/dialog'
import type { ArticleImageInsert } from '@/components/organisms/rich-text-editor/article-image'
import styles from '@/components/organisms/rich-text-editor/rich-text-editor.module.css'
import { Namespace } from '@/i18n/namespace'

type InsertImage = (
  file: File,
  meta: { alt: string; decorative: boolean },
) => Promise<ArticleImageInsert | null>

export type ImageInsertController = {
  cancelImage: () => void
  confirmImage: () => Promise<void>
  imageAlt: string
  imageAltError: boolean
  imageDecorative: boolean
  imageFile: File | null
  imageInput: RefObject<HTMLInputElement | null>
  openPicker: () => void
  selectImage: (event: ChangeEvent<HTMLInputElement>) => void
  setImageAlt: (value: string) => void
  setImageAltError: (value: boolean) => void
  setImageDecorative: (value: boolean) => void
}

// The picker opens from the toolbar, so the captured selection position must
// survive until the file is confirmed; the controls only render that state.
export function useImageInsert({
  editor,
  onImageFile,
}: {
  editor: Editor | null
  onImageFile?: InsertImage
}): ImageInsertController {
  const imageInput = useRef<HTMLInputElement>(null)
  const imagePosition = useRef<number | null>(null)
  const [imageFile, setImageFile] = useState<File | null>(null)
  const [imageAlt, setImageAlt] = useState('')
  const [imageDecorative, setImageDecorative] = useState(false)
  const [imageAltError, setImageAltError] = useState(false)

  const openPicker = () => {
    if (!editor) return
    imagePosition.current = editor.state.selection.from
    imageInput.current?.click()
  }

  const selectImage = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    setImageAlt('')
    setImageDecorative(false)
    setImageAltError(false)
    setImageFile(file)
  }

  const cancelImage = () => {
    setImageFile(null)
    setImageAltError(false)
  }

  const confirmImage = async () => {
    if (!imageFile || !onImageFile || !editor) return
    const alt = imageAlt.trim()
    if (!imageDecorative && alt === '') {
      setImageAltError(true)
      return
    }
    const file = imageFile
    const meta = {
      alt: imageDecorative ? '' : alt,
      decorative: imageDecorative,
    }
    setImageFile(null)
    setImageAltError(false)
    try {
      const inserted = await onImageFile(file, meta)
      if (!inserted) return
      const node = {
        type: 'image',
        attrs: {
          alt: meta.alt,
          decorative: meta.decorative,
          file_id: inserted.fileId ?? null,
          temp_id: inserted.tempId ?? null,
        },
      }
      const position = imagePosition.current
      if (position === null) editor.chain().focus().insertContent(node).run()
      else editor.chain().focus().insertContentAt(position, node).run()
    } finally {
      imagePosition.current = null
    }
  }

  return {
    cancelImage,
    confirmImage,
    imageAlt,
    imageAltError,
    imageDecorative,
    imageFile,
    imageInput,
    openPicker,
    selectImage,
    setImageAlt,
    setImageAltError,
    setImageDecorative,
  }
}

export function ImageInsertControls({
  controller,
}: {
  controller: ImageInsertController
}) {
  const { t } = useTranslation(Namespace.Common)
  const {
    cancelImage,
    confirmImage,
    imageAlt,
    imageAltError,
    imageDecorative,
    imageFile,
    imageInput,
    selectImage,
    setImageAlt,
    setImageAltError,
    setImageDecorative,
  } = controller
  return (
    <>
      <input
        ref={imageInput}
        hidden
        type='file'
        accept='image/png,image/jpeg,image/gif,image/webp'
        onChange={selectImage}
      />
      <Dialog
        open={imageFile !== null}
        onClose={cancelImage}
        title={t('editorImage')}
        description={t('editorImageAlt')}
      >
        <div className={styles.imageDialog}>
          <InputText
            aria-label={t('editorImageAlt')}
            disabled={imageDecorative}
            error={imageAltError}
            placeholder={t('editorImageAlt')}
            value={imageAlt}
            onChange={(event) => {
              setImageAlt(event.target.value)
              setImageAltError(false)
            }}
          />
          <CheckboxField
            className={styles.imageDecorative}
            checked={imageDecorative}
            label={t('editorImageDecorative')}
            onChange={(event) => {
              setImageDecorative(event.target.checked)
              setImageAltError(false)
            }}
          />
          {imageAltError ? (
            <Text role='alert'>{t('editorImageAltRequired')}</Text>
          ) : null}
        </div>
        <div className={styles.imageDialogActions}>
          <Button appearance='outlined' type='button' onClick={cancelImage}>
            {t('close')}
          </Button>
          <Button type='button' onClick={() => void confirmImage()}>
            {t('editorImageInsert')}
          </Button>
        </div>
      </Dialog>
    </>
  )
}
