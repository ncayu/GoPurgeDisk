import type { GlobalThemeOverrides } from 'naive-ui'

export type ThemeId =
  | 'midnight'
  | 'daylight'
  | 'emerald'
  | 'nebula'
  | 'sunset'
  | 'sakura'
  | 'nord'
  | 'crimson'
  | 'mint'
  | 'paper'

export interface ThemePreset {
  id: ThemeId
  name: string
  subtitle: string
  isDark: boolean
  accent: string
  accentHover: string
  accentSoft: string
  appBg: string
  sidebarBg: string
  cardBg: string
  borderColor: string
  textColor: string
  previewColors: [string, string, string, string]
  naiveOverrides: GlobalThemeOverrides
}

function makeOverrides(
  isDark: boolean,
  accent: string,
  accentHover: string,
  accentPressed: string,
  cardBg: string,
  borderColor: string,
): GlobalThemeOverrides {
  return {
    common: {
      primaryColor: accent,
      primaryColorHover: accentHover,
      primaryColorPressed: accentPressed,
      primaryColorSuppl: accent,
      cardColor: cardBg,
      modalColor: cardBg,
      popoverColor: cardBg,
      borderColor,
      ...(isDark
        ? {
            bodyColor: 'transparent',
          }
        : {}),
    },
  }
}

export const THEME_PRESETS: ThemePreset[] = [
  {
    id: 'midnight',
    name: '深海星夜',
    subtitle: '经典深邃蓝黑，与图标色调浑然一体',
    isDark: true,
    accent: '#2563eb',
    accentHover: '#3b82f6',
    accentSoft: 'rgba(37, 99, 235, 0.16)',
    appBg: '#020617',
    sidebarBg: '#0f172a',
    cardBg: '#0f172a',
    borderColor: '#1e293b',
    textColor: '#f1f5f9',
    previewColors: ['#020617', '#0f172a', '#2563eb', '#06b6d4'],
    naiveOverrides: makeOverrides(true, '#3b82f6', '#60a5fa', '#2563eb', '#0f172a', '#1e293b'),
  },
  {
    id: 'daylight',
    name: '极简清白',
    subtitle: '通透明亮办公风格，日间清晰锐利',
    isDark: false,
    accent: '#2563eb',
    accentHover: '#3b82f6',
    accentSoft: 'rgba(37, 99, 235, 0.1)',
    appBg: '#f1f5f9',
    sidebarBg: '#ffffff',
    cardBg: '#ffffff',
    borderColor: '#e2e8f0',
    textColor: '#0f172a',
    previewColors: ['#f1f5f9', '#ffffff', '#2563eb', '#0ea5e9'],
    naiveOverrides: makeOverrides(false, '#2563eb', '#3b82f6', '#1d4ed8', '#ffffff', '#e2e8f0'),
  },
  {
    id: 'emerald',
    name: '翡翠暗林',
    subtitle: '低饱和墨绿暗色，长时间查看更护眼',
    isDark: true,
    accent: '#10b981',
    accentHover: '#34d399',
    accentSoft: 'rgba(16, 185, 129, 0.16)',
    appBg: '#03120e',
    sidebarBg: '#071f18',
    cardBg: '#09261e',
    borderColor: '#134e3a',
    textColor: '#ecfdf5',
    previewColors: ['#03120e', '#071f18', '#10b981', '#14b8a6'],
    naiveOverrides: makeOverrides(true, '#10b981', '#34d399', '#059669', '#09261e', '#134e3a'),
  },
  {
    id: 'nebula',
    name: '星云幻紫',
    subtitle: '深邃靛紫与霓虹紫罗兰，充满极客质感',
    isDark: true,
    accent: '#8b5cf6',
    accentHover: '#a78bfa',
    accentSoft: 'rgba(139, 92, 246, 0.18)',
    appBg: '#0b0719',
    sidebarBg: '#140d2b',
    cardBg: '#181033',
    borderColor: '#2e1f5e',
    textColor: '#f5f3ff',
    previewColors: ['#0b0719', '#140d2b', '#8b5cf6', '#ec4899'],
    naiveOverrides: makeOverrides(true, '#8b5cf6', '#a78bfa', '#7c3aed', '#181033', '#2e1f5e'),
  },
  {
    id: 'sunset',
    name: '琥珀暖阳',
    subtitle: '低蓝光温暖炭黑配琥珀橙，夜间舒适柔和',
    isDark: true,
    accent: '#f59e0b',
    accentHover: '#fbbf24',
    accentSoft: 'rgba(245, 158, 11, 0.16)',
    appBg: '#120d08',
    sidebarBg: '#1c150e',
    cardBg: '#211911',
    borderColor: '#3f2e1d',
    textColor: '#fffbeb',
    previewColors: ['#120d08', '#1c150e', '#f59e0b', '#fb7185'],
    naiveOverrides: makeOverrides(true, '#f59e0b', '#fbbf24', '#d97706', '#211911', '#3f2e1d'),
  },
  {
    id: 'sakura',
    name: '樱雾浅白',
    subtitle: '温柔暖白底搭配樱花粉紫，轻盈精致',
    isDark: false,
    accent: '#db2777',
    accentHover: '#ec4899',
    accentSoft: 'rgba(219, 39, 119, 0.1)',
    appBg: '#fdf2f8',
    sidebarBg: '#ffffff',
    cardBg: '#ffffff',
    borderColor: '#fbcfe8',
    textColor: '#1f2937',
    previewColors: ['#fdf2f8', '#ffffff', '#db2777', '#a855f7'],
    naiveOverrides: makeOverrides(false, '#db2777', '#ec4899', '#be185d', '#ffffff', '#fbcfe8'),
  },
  {
    id: 'nord',
    name: '极地冰川',
    subtitle: '经典 Nord 灰蓝冷调配冰川青，沉稳耐看',
    isDark: true,
    accent: '#38bdf8',
    accentHover: '#7dd3fc',
    accentSoft: 'rgba(56, 189, 248, 0.16)',
    appBg: '#1e2430',
    sidebarBg: '#252c3a',
    cardBg: '#2b3344',
    borderColor: '#3b4559',
    textColor: '#eceff4',
    previewColors: ['#1e2430', '#252c3a', '#38bdf8', '#88c0d0'],
    naiveOverrides: makeOverrides(true, '#38bdf8', '#7dd3fc', '#0284c7', '#2b3344', '#3b4559'),
  },
  {
    id: 'crimson',
    name: '暗夜绯红',
    subtitle: '黑曜石深底搭配绯红高光，锐利酷炫',
    isDark: true,
    accent: '#e11d48',
    accentHover: '#f43f5e',
    accentSoft: 'rgba(225, 29, 72, 0.18)',
    appBg: '#0c0a0d',
    sidebarBg: '#161117',
    cardBg: '#1b141c',
    borderColor: '#3a222d',
    textColor: '#fff1f2',
    previewColors: ['#0c0a0d', '#161117', '#e11d48', '#fb7185'],
    naiveOverrides: makeOverrides(true, '#f43f5e', '#fb7185', '#e11d48', '#1b141c', '#3a222d'),
  },
  {
    id: 'mint',
    name: '薄荷晴空',
    subtitle: '清爽薄荷浅绿底配翡翠主色，清新护眼',
    isDark: false,
    accent: '#059669',
    accentHover: '#10b981',
    accentSoft: 'rgba(5, 150, 105, 0.1)',
    appBg: '#ecfdf5',
    sidebarBg: '#ffffff',
    cardBg: '#ffffff',
    borderColor: '#a7f3d0',
    textColor: '#064e3b',
    previewColors: ['#ecfdf5', '#ffffff', '#059669', '#14b8a6'],
    naiveOverrides: makeOverrides(false, '#059669', '#10b981', '#047857', '#ffffff', '#a7f3d0'),
  },
  {
    id: 'paper',
    name: '暖纸书香',
    subtitle: '低眩光羊皮纸暖米色调，温和舒适不刺眼',
    isDark: false,
    accent: '#d97706',
    accentHover: '#f59e0b',
    accentSoft: 'rgba(217, 119, 6, 0.12)',
    appBg: '#f8f4ec',
    sidebarBg: '#fffdf9',
    cardBg: '#fffdf9',
    borderColor: '#e7dcc8',
    textColor: '#292524',
    previewColors: ['#f8f4ec', '#fffdf9', '#d97706', '#ea580c'],
    naiveOverrides: makeOverrides(false, '#d97706', '#f59e0b', '#b45309', '#fffdf9', '#e7dcc8'),
  },
]

export function getThemePreset(id: string): ThemePreset {
  return THEME_PRESETS.find((t) => t.id === id) || THEME_PRESETS[0]
}
