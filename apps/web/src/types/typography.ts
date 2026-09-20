export type TypographyWeight = 'light' | 'normal' | 'medium' | 'bold'
export type TypographySize =
  | 'small'
  | 'normal'
  | 'medium'
  | 'large'
  | 'extraLarge'
  | 'extraLarge2'
  | 'extraLarge3'
  | 'extraLarge4'
export type TypographyTextStyle = 'normal' | 'italic'
export interface TypographyProps {
  typographyWeight?: TypographyWeight
  typographySize?: TypographySize
  typographyTextStyle?: TypographyTextStyle
}
