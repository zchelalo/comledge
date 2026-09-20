export const TypographyTypes = {
  Weight: 'weight',
  Size: 'size',
  TextStyle: 'textStyle',
} as const
export const TYPOGRAPHY_CLASSNAMES = {
  [TypographyTypes.Weight]: {
    light: 'fontWeightLight',
    normal: 'fontWeightNormal',
    medium: 'fontWeightMedium',
    bold: 'fontWeightBold',
  },
  [TypographyTypes.Size]: {
    small: 'fontSizeXs',
    normal: 'fontSizeSm',
    medium: 'fontSizeBase',
    large: 'fontSizeLg',
    extraLarge: 'fontSizeXl',
    extraLarge2: 'fontSize2xl',
    extraLarge3: 'fontSize3xl',
    extraLarge4: 'fontSize4xl',
  },
  [TypographyTypes.TextStyle]: {
    normal: 'fontStyleNormal',
    italic: 'fontStyleItalic',
  },
} as const
