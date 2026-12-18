import type { GlobalThemeOverrides } from 'naive-ui'

export const camThemeOverrides: GlobalThemeOverrides = {
  common: {
    primaryColor: '#2563EB',
    primaryColorHover: '#1D4ED8',
    primaryColorPressed: '#1E40AF',
    primaryColorSuppl: '#3B82F6',
    borderRadius: '6px',
    fontSize: '13px',
    heightMedium: '32px',
    heightSmall: '28px',
    bodyColor: '#F4F6F9',
    cardColor: '#FFFFFF',
    borderColor: '#E2E8F0',
  },
  Card: {
    paddingSmall: '12px 14px',
    titleFontSizeSmall: '13px',
    titleFontWeight: '600',
  },
  Form: {
    labelFontSizeTopMedium: '12px',
    feedbackFontSizeMedium: '11px',
  },
  InputNumber: {
    paddingSmall: '0 8px',
  },
}
