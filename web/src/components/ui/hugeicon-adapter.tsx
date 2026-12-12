/*
Copyright (C) 2023-2026 Uter.ai

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@uter.ai
*/
/**
 * UDS8 图标适配层（UDS8-S10）：全站图标统一由 hugeicons 渲染。
 *
 * 这是 lucide-react 的语义兼容层：导出同名组件与 Provider，内部走
 * `@hugeicons/react` 的 `HugeiconsIcon`。业务代码 JSX 用法不变，只需把
 * import 来源切到本模块。映射优先用 hugeicons 官方 lucide 兼容别名；
 * 未命中者按图标旁文字语义选图（如 Gauge→速度仪表、FileDiff→文件对比、
 * Loader2→加载中、Globe2→地球）。禁止手工增删图标名而不校验真实导出。
 */
import * as HugeIcons from '@hugeicons/core-free-icons'
import { HugeiconsIcon } from '@hugeicons/react'
import type { ComponentType, ReactNode, Ref, SVGProps } from 'react'
import { createContext, forwardRef, useContext } from 'react'

type IconNode = Parameters<typeof HugeiconsIcon>[0]['icon']

export type LucideProps = Omit<SVGProps<SVGSVGElement>, 'ref'> & {
  size?: string | number
  strokeWidth?: number
  absoluteStrokeWidth?: boolean
}
export type LucideIcon = ComponentType<LucideProps> & { displayName?: string }

type IconCtxValue = { size: number; strokeWidth: number }
const IconContext = createContext<IconCtxValue>({ size: 18, strokeWidth: 2 })

/** 全局图标基线：与 lucide 的 LucideProvider 语义一致（18px / stroke 2）。 */
export function LucideProvider({
  children,
  size,
  strokeWidth,
}: {
  children: ReactNode
  size?: number
  strokeWidth?: number
}) {
  return (
    <IconContext.Provider
      value={{ size: size ?? 18, strokeWidth: strokeWidth ?? 2 }}
    >
      {children}
    </IconContext.Provider>
  )
}

/** UDS8 语义别名：新代码优先用这个名字。 */
export const HugeIconProvider = LucideProvider

function buildIcon(node: IconNode, displayName: string): LucideIcon {
  const Comp = forwardRef(function Icon(
    { size, strokeWidth, ...rest }: LucideProps,
    ref: Ref<SVGSVGElement>
  ) {
    const ctx = useContext(IconContext)
    return (
      <HugeiconsIcon
        ref={ref}
        icon={node}
        size={size ?? ctx.size}
        strokeWidth={strokeWidth ?? ctx.strokeWidth}
        data-icon={displayName}
        {...rest}
      />
    )
  })
  Comp.displayName = displayName
  return Comp as LucideIcon
}

export const Activity = buildIcon(HugeIcons.Activity01Icon, 'Activity')
export const AlertCircle = buildIcon(HugeIcons.AlertCircleIcon, 'AlertCircle')
export const AlertTriangle = buildIcon(HugeIcons.Alert01Icon, 'AlertTriangle')
export const AppWindow = buildIcon(HugeIcons.AppWindowIcon, 'AppWindow')
export const AreaChart = buildIcon(HugeIcons.Chart01Icon, 'AreaChart')
export const ArrowDown = buildIcon(HugeIcons.ArrowDown01Icon, 'ArrowDown')
export const ArrowDownIcon = buildIcon(
  HugeIcons.ArrowDown01Icon,
  'ArrowDownIcon'
)
export const ArrowDownRight = buildIcon(
  HugeIcons.ArrowDownRight01Icon,
  'ArrowDownRight'
)
export const ArrowDownToLine = buildIcon(
  HugeIcons.ArrowDownToLineIcon,
  'ArrowDownToLine'
)
export const ArrowDownUp = buildIcon(HugeIcons.ArrowUpDownIcon, 'ArrowDownUp')
export const ArrowLeft = buildIcon(HugeIcons.ArrowLeft01Icon, 'ArrowLeft')
export const ArrowLeftIcon = buildIcon(
  HugeIcons.ArrowLeft01Icon,
  'ArrowLeftIcon'
)
export const ArrowLeftRight = buildIcon(
  HugeIcons.ArrowLeftRightIcon,
  'ArrowLeftRight'
)
export const ArrowRight = buildIcon(HugeIcons.ArrowRight01Icon, 'ArrowRight')
export const ArrowRightIcon = buildIcon(
  HugeIcons.ArrowRight01Icon,
  'ArrowRightIcon'
)
export const ArrowRightLeft = buildIcon(
  HugeIcons.ArrowLeftRightIcon,
  'ArrowRightLeft'
)
export const ArrowUp = buildIcon(HugeIcons.ArrowUp01Icon, 'ArrowUp')
export const ArrowUpCircle = buildIcon(
  HugeIcons.CircleArrowUpIcon,
  'ArrowUpCircle'
)
export const ArrowUpDown = buildIcon(HugeIcons.ArrowUpDownIcon, 'ArrowUpDown')
export const ArrowUpFromLine = buildIcon(
  HugeIcons.ArrowUpFromLineIcon,
  'ArrowUpFromLine'
)
export const ArrowUpRight = buildIcon(
  HugeIcons.ArrowUpRight01Icon,
  'ArrowUpRight'
)
export const AudioLines = buildIcon(HugeIcons.AudioLinesIcon, 'AudioLines')
export const Ban = buildIcon(HugeIcons.BanIcon, 'Ban')
export const BarChart3 = buildIcon(HugeIcons.BarChartIcon, 'BarChart3')
export const BarChartIcon = buildIcon(HugeIcons.BarChartIcon, 'BarChartIcon')
export const Bell = buildIcon(HugeIcons.Notification01Icon, 'Bell')
export const Blend = buildIcon(HugeIcons.BlendIcon, 'Blend')
export const BookIcon = buildIcon(HugeIcons.Book01Icon, 'BookIcon')
export const BookOpen = buildIcon(HugeIcons.BookOpen01Icon, 'BookOpen')
export const Bot = buildIcon(HugeIcons.BotIcon, 'Bot')
export const BotMessageSquare = buildIcon(
  HugeIcons.ChatBotIcon,
  'BotMessageSquare'
)
export const Box = buildIcon(HugeIcons.PackageIcon, 'Box')
export const Boxes = buildIcon(HugeIcons.Package01Icon, 'Boxes')
export const Braces = buildIcon(HugeIcons.BracesIcon, 'Braces')
export const BrainIcon = buildIcon(HugeIcons.BrainIcon, 'BrainIcon')
export const Browser = buildIcon(HugeIcons.BrowserIcon, 'Browser')
export const Building2 = buildIcon(HugeIcons.Building02Icon, 'Building2')
export const Cable = buildIcon(HugeIcons.UsbIcon, 'Cable')
export const Calculator = buildIcon(HugeIcons.CalculatorIcon, 'Calculator')
export const Calendar = buildIcon(HugeIcons.Calendar01Icon, 'Calendar')
export const CalendarClock = buildIcon(
  HugeIcons.TimeScheduleIcon,
  'CalendarClock'
)
export const CalendarDays = buildIcon(HugeIcons.Calendar02Icon, 'CalendarDays')
export const CameraIcon = buildIcon(HugeIcons.Camera01Icon, 'CameraIcon')
export const Check = buildIcon(HugeIcons.Tick01Icon, 'Check')
export const CheckCheck = buildIcon(HugeIcons.TickDouble01Icon, 'CheckCheck')
export const CheckCircle2 = buildIcon(
  HugeIcons.CheckmarkCircle01Icon,
  'CheckCircle2'
)
export const CheckCircleIcon = buildIcon(
  HugeIcons.CheckmarkCircle01Icon,
  'CheckCircleIcon'
)
export const CheckIcon = buildIcon(HugeIcons.Tick01Icon, 'CheckIcon')
export const CheckSquare = buildIcon(
  HugeIcons.CheckmarkSquare01Icon,
  'CheckSquare'
)
export const ChevronDown = buildIcon(HugeIcons.ArrowDown01Icon, 'ChevronDown')
export const ChevronDownIcon = buildIcon(
  HugeIcons.ArrowDown01Icon,
  'ChevronDownIcon'
)
export const ChevronLeft = buildIcon(HugeIcons.ArrowLeft01Icon, 'ChevronLeft')
export const ChevronLeftIcon = buildIcon(
  HugeIcons.ArrowLeft01Icon,
  'ChevronLeftIcon'
)
export const ChevronRight = buildIcon(
  HugeIcons.ArrowRight01Icon,
  'ChevronRight'
)
export const ChevronRightIcon = buildIcon(
  HugeIcons.ArrowRight01Icon,
  'ChevronRightIcon'
)
export const ChevronUp = buildIcon(HugeIcons.ArrowUp01Icon, 'ChevronUp')
export const ChevronsLeft = buildIcon(
  HugeIcons.ArrowLeftDoubleIcon,
  'ChevronsLeft'
)
export const ChevronsRight = buildIcon(
  HugeIcons.ArrowRightDoubleIcon,
  'ChevronsRight'
)
export const ChevronsUpDown = buildIcon(
  HugeIcons.ArrowUpDownIcon,
  'ChevronsUpDown'
)
export const ChevronsUpDownIcon = buildIcon(
  HugeIcons.ArrowUpDownIcon,
  'ChevronsUpDownIcon'
)
export const Circle = buildIcon(HugeIcons.CircleIcon, 'Circle')
export const CircleAlert = buildIcon(HugeIcons.AlertCircleIcon, 'CircleAlert')
export const CircleCheck = buildIcon(
  HugeIcons.CheckmarkCircle01Icon,
  'CircleCheck'
)
export const CircleDashed = buildIcon(
  HugeIcons.CircleDashedIcon,
  'CircleDashed'
)
export const CircleDollarSign = buildIcon(
  HugeIcons.CircleDollarSignIcon,
  'CircleDollarSign'
)
export const CircleEllipsis = buildIcon(
  HugeIcons.CircleEllipsisIcon,
  'CircleEllipsis'
)
export const CircleHelp = buildIcon(HugeIcons.HelpCircleIcon, 'CircleHelp')
export const CircleIcon = buildIcon(HugeIcons.CircleIcon, 'CircleIcon')
export const CircleQuestionMark = buildIcon(
  HugeIcons.CircleQuestionMarkIcon,
  'CircleQuestionMark'
)
export const CircleX = buildIcon(HugeIcons.CancelCircleIcon, 'CircleX')
export const Clapperboard = buildIcon(HugeIcons.FilmRoll01Icon, 'Clapperboard')
export const ClipboardList = buildIcon(HugeIcons.CheckListIcon, 'ClipboardList')
export const ClipboardPaste = buildIcon(
  HugeIcons.FilePasteIcon,
  'ClipboardPaste'
)
export const Clock3 = buildIcon(HugeIcons.Clock03Icon, 'Clock3')
export const ClockIcon = buildIcon(HugeIcons.Clock01Icon, 'ClockIcon')
export const Cloud = buildIcon(HugeIcons.CloudIcon, 'Cloud')
export const Code = buildIcon(HugeIcons.CodeIcon, 'Code')
export const Code2 = buildIcon(HugeIcons.CodeIcon, 'Code2')
export const CodeSquareIcon = buildIcon(
  HugeIcons.CodeSquareIcon,
  'CodeSquareIcon'
)
export const Coins = buildIcon(HugeIcons.Coins01Icon, 'Coins')
export const Combine = buildIcon(HugeIcons.CombineIcon, 'Combine')
export const Copy = buildIcon(HugeIcons.Copy01Icon, 'Copy')
export const CopyIcon = buildIcon(HugeIcons.Copy01Icon, 'CopyIcon')
export const Cpu = buildIcon(HugeIcons.CpuIcon, 'Cpu')
export const CpuIcon = buildIcon(HugeIcons.CpuIcon, 'CpuIcon')
export const CreditCard = buildIcon(HugeIcons.CreditCardIcon, 'CreditCard')
export const Crown = buildIcon(HugeIcons.CrownIcon, 'Crown')
export const Database = buildIcon(HugeIcons.DatabaseIcon, 'Database')
export const DollarSign = buildIcon(HugeIcons.Dollar01Icon, 'DollarSign')
export const DotIcon = buildIcon(HugeIcons.DotIcon, 'DotIcon')
export const Download = buildIcon(HugeIcons.Download01Icon, 'Download')
export const DownloadIcon = buildIcon(HugeIcons.Download01Icon, 'DownloadIcon')
export const Edit = buildIcon(HugeIcons.Edit01Icon, 'Edit')
export const Eraser = buildIcon(HugeIcons.EraserIcon, 'Eraser')
export const ExternalLinkIcon = buildIcon(
  HugeIcons.ExternalLinkIcon,
  'ExternalLinkIcon'
)
export const Eye = buildIcon(HugeIcons.ViewIcon, 'Eye')
export const EyeOff = buildIcon(HugeIcons.ViewOffIcon, 'EyeOff')
export const File = buildIcon(HugeIcons.File01Icon, 'File')
export const FileCode2 = buildIcon(HugeIcons.FileScriptIcon, 'FileCode2')
export const FileDiff = buildIcon(HugeIcons.FileDiffIcon, 'FileDiff')
export const FileIcon = buildIcon(HugeIcons.File01Icon, 'FileIcon')
export const FileKey2 = buildIcon(HugeIcons.FileKeyIcon, 'FileKey2')
export const FileText = buildIcon(HugeIcons.File02Icon, 'FileText')
export const FileWarning = buildIcon(
  HugeIcons.FileExclamationPointIcon,
  'FileWarning'
)
export const Filter = buildIcon(HugeIcons.FilterIcon, 'Filter')
export const Flame = buildIcon(HugeIcons.FireIcon, 'Flame')
export const FlaskConical = buildIcon(HugeIcons.TestTubeIcon, 'FlaskConical')
export const FolderOpen = buildIcon(HugeIcons.FolderOpenIcon, 'FolderOpen')
export const FolderPlus = buildIcon(HugeIcons.FolderAddIcon, 'FolderPlus')
export const Gauge = buildIcon(HugeIcons.GaugeIcon, 'Gauge')
export const Gem = buildIcon(HugeIcons.GemIcon, 'Gem')
export const Gift = buildIcon(HugeIcons.GiftIcon, 'Gift')
export const GitBranch = buildIcon(HugeIcons.GitBranchIcon, 'GitBranch')
export const GitMerge = buildIcon(HugeIcons.GitMergeIcon, 'GitMerge')
export const Globe = buildIcon(HugeIcons.GlobeIcon, 'Globe')
export const Globe2 = buildIcon(HugeIcons.Globe02Icon, 'Globe2')
export const GlobeIcon = buildIcon(HugeIcons.GlobeIcon, 'GlobeIcon')
export const GraduationCapIcon = buildIcon(
  HugeIcons.Mortarboard01Icon,
  'GraduationCapIcon'
)
export const Grid2X2 = buildIcon(HugeIcons.Grid2x2Icon, 'Grid2X2')
export const GridView = buildIcon(HugeIcons.GridViewIcon, 'GridView')
export const GripHorizontal = buildIcon(
  HugeIcons.DragDropHorizontalIcon,
  'GripHorizontal'
)
export const GripVertical = buildIcon(HugeIcons.Drag01Icon, 'GripVertical')
export const Handshake = buildIcon(HugeIcons.Agreement01Icon, 'Handshake')
export const HardDrive = buildIcon(HugeIcons.HardDriveIcon, 'HardDrive')
export const Hash = buildIcon(HugeIcons.HashtagIcon, 'Hash')
export const Headphones = buildIcon(HugeIcons.HeadphonesIcon, 'Headphones')
export const HeartHandshake = buildIcon(
  HugeIcons.HeartHandshakeIcon,
  'HeartHandshake'
)
export const HeartPulse = buildIcon(HugeIcons.Cardiogram01Icon, 'HeartPulse')
export const HelpCircle = buildIcon(HugeIcons.HelpCircleIcon, 'HelpCircle')
export const History = buildIcon(HugeIcons.WorkHistoryIcon, 'History')
export const Home = buildIcon(HugeIcons.Home01Icon, 'Home')
export const Hourglass = buildIcon(HugeIcons.HourglassIcon, 'Hourglass')
export const Image = buildIcon(HugeIcons.Image01Icon, 'Image')
export const ImageIcon = buildIcon(HugeIcons.Image01Icon, 'ImageIcon')
export const ImageOff = buildIcon(HugeIcons.ImageNotFound01Icon, 'ImageOff')
export const ImageUp = buildIcon(HugeIcons.ImageUploadIcon, 'ImageUp')
export const Info = buildIcon(HugeIcons.InformationCircleIcon, 'Info')
export const Key = buildIcon(HugeIcons.Key01Icon, 'Key')
export const KeyRound = buildIcon(HugeIcons.Key02Icon, 'KeyRound')
export const Landmark = buildIcon(HugeIcons.Building03Icon, 'Landmark')
export const Languages = buildIcon(HugeIcons.LanguageCircleIcon, 'Languages')
export const Laptop = buildIcon(HugeIcons.LaptopIcon, 'Laptop')
export const Layers = buildIcon(HugeIcons.Layers01Icon, 'Layers')
export const Layers3 = buildIcon(HugeIcons.Layers01Icon, 'Layers3')
export const Layout = buildIcon(HugeIcons.Layout01Icon, 'Layout')
export const LayoutDashboard = buildIcon(
  HugeIcons.DashboardSquare01Icon,
  'LayoutDashboard'
)
export const LayoutTemplate = buildIcon(
  HugeIcons.Layout01Icon,
  'LayoutTemplate'
)
export const Lightbulb = buildIcon(HugeIcons.BulbIcon, 'Lightbulb')
export const Link = buildIcon(HugeIcons.Link01Icon, 'Link')
export const Link2 = buildIcon(HugeIcons.Link02Icon, 'Link2')
export const Link2Off = buildIcon(HugeIcons.UnlinkIcon, 'Link2Off')
export const List = buildIcon(HugeIcons.ListViewIcon, 'List')
export const ListChecks = buildIcon(HugeIcons.CheckListIcon, 'ListChecks')
export const ListFilter = buildIcon(HugeIcons.FilterIcon, 'ListFilter')
export const ListOrdered = buildIcon(
  HugeIcons.LeftToRightListNumberIcon,
  'ListOrdered'
)
export const ListPlus = buildIcon(HugeIcons.AddToListIcon, 'ListPlus')
export const ListTodo = buildIcon(HugeIcons.CheckListIcon, 'ListTodo')
export const ListTree = buildIcon(HugeIcons.HierarchyFilesIcon, 'ListTree')
export const Loader2 = buildIcon(HugeIcons.Loading01Icon, 'Loader2')
export const Loader2Icon = buildIcon(HugeIcons.Loading01Icon, 'Loader2Icon')
export const LoaderCircle = buildIcon(HugeIcons.Loading03Icon, 'LoaderCircle')
export const LockKeyhole = buildIcon(HugeIcons.LockKeyIcon, 'LockKeyhole')
export const LogIn = buildIcon(HugeIcons.Login01Icon, 'LogIn')
export const LogOut = buildIcon(HugeIcons.Logout01Icon, 'LogOut')
/**
 * 「进入 / 登录」的视觉别名。
 *
 * 坑：@hugeicons 这两个图标的箭头方向与命名相反 ——
 *   Login01Icon（LogIn）门框在右、箭头指向左，视觉是「从门里离开」；
 *   Logout01Icon（LogOut）门框在左、箭头指向右，视觉才是「走进门里」。
 * 所以「登录」按钮一律用本别名，不要直接写 LogIn，否则按钮会像登出。
 * 已用 path 数据核对：Login01 的箭头 `M15.5 12H3` 向左，Logout01 的 `M21 12H8.5` 向右。
 */
export const SignInIcon = buildIcon(HugeIcons.Logout01Icon, 'SignInIcon')
export const Mail = buildIcon(HugeIcons.Mail01Icon, 'Mail')
export const Maximize2 = buildIcon(HugeIcons.Maximize02Icon, 'Maximize2')
export const Megaphone = buildIcon(HugeIcons.Megaphone01Icon, 'Megaphone')
export const Menu = buildIcon(HugeIcons.Menu01Icon, 'Menu')
export const MessageCircleIcon = buildIcon(
  HugeIcons.BubbleChatIcon,
  'MessageCircleIcon'
)
export const MessageCircleWarning = buildIcon(
  HugeIcons.MessageCircleWarningIcon,
  'MessageCircleWarning'
)
export const MessageSquare = buildIcon(HugeIcons.Message01Icon, 'MessageSquare')
export const MessageSquarePlusIcon = buildIcon(
  HugeIcons.MessageAdd01Icon,
  'MessageSquarePlusIcon'
)
export const MicIcon = buildIcon(HugeIcons.Mic01Icon, 'MicIcon')
export const Minus = buildIcon(HugeIcons.MinusSignIcon, 'Minus')
export const Monitor = buildIcon(HugeIcons.ComputerIcon, 'Monitor')
export const Moon = buildIcon(HugeIcons.MoonIcon, 'Moon')
export const MoreHorizontal = buildIcon(
  HugeIcons.MoreHorizontalIcon,
  'MoreHorizontal'
)
export const MousePointer2 = buildIcon(HugeIcons.Cursor02Icon, 'MousePointer2')
export const Move = buildIcon(HugeIcons.MoveIcon, 'Move')
export const Music = buildIcon(HugeIcons.MusicNote01Icon, 'Music')
export const NotepadTextIcon = buildIcon(
  HugeIcons.NotepadTextIcon,
  'NotepadTextIcon'
)
export const Package = buildIcon(HugeIcons.PackageIcon, 'Package')
export const PaintBucket = buildIcon(HugeIcons.PaintBucketIcon, 'PaintBucket')
export const Paintbrush = buildIcon(HugeIcons.PaintBrush01Icon, 'Paintbrush')
export const Palette = buildIcon(HugeIcons.ColorPickerIcon, 'Palette')
export const PanelLeft = buildIcon(HugeIcons.PanelLeftIcon, 'PanelLeft')
export const PanelLeftOpen = buildIcon(
  HugeIcons.PanelLeftOpenIcon,
  'PanelLeftOpen'
)
export const PaperclipIcon = buildIcon(
  HugeIcons.AttachmentIcon,
  'PaperclipIcon'
)
export const Pause = buildIcon(HugeIcons.PauseIcon, 'Pause')
// UDS8 图标语义修正：PencilIcon 是竖立铅笔，在 18px 操作列里会被看成火箭 /
// 房子；编辑动作统一用斜铅笔 PencilEdit01，运营一眼能认出「可编辑」。
export const Pencil = buildIcon(HugeIcons.PencilEdit01Icon, 'Pencil')
export const PieChart = buildIcon(HugeIcons.PieChartIcon, 'PieChart')
export const Play = buildIcon(HugeIcons.PlayIcon, 'Play')
export const PlugZap = buildIcon(HugeIcons.ElectricPlugsIcon, 'PlugZap')
export const Plus = buildIcon(HugeIcons.Add01Icon, 'Plus')
export const PlusCircle = buildIcon(HugeIcons.AddCircleIcon, 'PlusCircle')
export const PlusIcon = buildIcon(HugeIcons.Add01Icon, 'PlusIcon')
export const Power = buildIcon(HugeIcons.PowerServiceIcon, 'Power')
export const PowerOff = buildIcon(HugeIcons.ShutDownIcon, 'PowerOff')
export const Presentation = buildIcon(
  HugeIcons.Presentation01Icon,
  'Presentation'
)
export const Puzzle = buildIcon(HugeIcons.PuzzleIcon, 'Puzzle')
export const QrCode = buildIcon(HugeIcons.QrCodeIcon, 'QrCode')
export const Radio = buildIcon(HugeIcons.RadioIcon, 'Radio')
export const RadioTower = buildIcon(
  HugeIcons.InternetAntenna01Icon,
  'RadioTower'
)
export const Receipt = buildIcon(HugeIcons.Invoice01Icon, 'Receipt')
export const RefreshCcw = buildIcon(HugeIcons.RefreshIcon, 'RefreshCcw')
export const RefreshCw = buildIcon(HugeIcons.RefreshIcon, 'RefreshCw')
// UDS8 图标语义修正：RotateLeft01 的路径带折线 / 指针，小尺寸下像断裂箭头；
// 重置、恢复默认统一用闭合循环箭头 RefreshIcon。
export const RotateCcw = buildIcon(HugeIcons.RefreshIcon, 'RotateCcw')
export const RotateCw = buildIcon(HugeIcons.RotateClockwiseIcon, 'RotateCw')
export const Route = buildIcon(HugeIcons.Route01Icon, 'Route')
export const Save = buildIcon(HugeIcons.FloppyDiskIcon, 'Save')
export const Scissors = buildIcon(HugeIcons.ScissorIcon, 'Scissors')
export const ScreenShareIcon = buildIcon(
  HugeIcons.ScreenShareIcon,
  'ScreenShareIcon'
)
export const ScrollText = buildIcon(HugeIcons.ScrollIcon, 'ScrollText')
export const Search = buildIcon(HugeIcons.Search01Icon, 'Search')
export const SearchIcon = buildIcon(HugeIcons.Search01Icon, 'SearchIcon')
export const Send = buildIcon(HugeIcons.MailSend01Icon, 'Send')
export const SendIcon = buildIcon(HugeIcons.MailSend01Icon, 'SendIcon')
export const Server = buildIcon(HugeIcons.ServerStack01Icon, 'Server')
export const ServerCog = buildIcon(HugeIcons.ServerCogIcon, 'ServerCog')
export const Settings = buildIcon(HugeIcons.Settings01Icon, 'Settings')
export const Settings2 = buildIcon(HugeIcons.Settings02Icon, 'Settings2')
export const Share2 = buildIcon(HugeIcons.Share02Icon, 'Share2')
export const Shield = buildIcon(HugeIcons.Shield01Icon, 'Shield')
export const ShieldAlert = buildIcon(HugeIcons.ShieldAlertIcon, 'ShieldAlert')
export const ShieldCheck = buildIcon(HugeIcons.SecurityCheckIcon, 'ShieldCheck')
export const Shuffle = buildIcon(HugeIcons.ShuffleIcon, 'Shuffle')
export const Sigma = buildIcon(HugeIcons.SigmaIcon, 'Sigma')
export const SlidersHorizontal = buildIcon(
  HugeIcons.SlidersHorizontalIcon,
  'SlidersHorizontal'
)
export const SlidersHorizontalIcon = buildIcon(
  HugeIcons.SlidersHorizontalIcon,
  'SlidersHorizontalIcon'
)
export const Smartphone = buildIcon(HugeIcons.SmartPhone01Icon, 'Smartphone')
export const Sparkles = buildIcon(HugeIcons.SparklesIcon, 'Sparkles')
export const SquareArrowOutUpRight = buildIcon(
  HugeIcons.SquareArrowOutUpRightIcon,
  'SquareArrowOutUpRight'
)
export const SquareIcon = buildIcon(HugeIcons.SquareIcon, 'SquareIcon')
export const Sun = buildIcon(HugeIcons.Sun01Icon, 'Sun')
export const Table = buildIcon(HugeIcons.TableIcon, 'Table')
export const Table2 = buildIcon(HugeIcons.Table02Icon, 'Table2')
export const Tag = buildIcon(HugeIcons.Tag01Icon, 'Tag')
export const Tags = buildIcon(HugeIcons.TagsIcon, 'Tags')
export const Target = buildIcon(HugeIcons.Target01Icon, 'Target')
export const Terminal = buildIcon(HugeIcons.ComputerTerminal01Icon, 'Terminal')
export const TerminalSquare = buildIcon(
  HugeIcons.TerminalIcon,
  'TerminalSquare'
)
export const TestTube = buildIcon(HugeIcons.TestTubeIcon, 'TestTube')
export const Ticket = buildIcon(HugeIcons.Ticket01Icon, 'Ticket')
export const Timer = buildIcon(HugeIcons.Timer01Icon, 'Timer')
export const Trash2 = buildIcon(HugeIcons.Delete02Icon, 'Trash2')
export const Trash2Icon = buildIcon(HugeIcons.Delete02Icon, 'Trash2Icon')
export const TrendingDown = buildIcon(
  HugeIcons.AnalyticsDownIcon,
  'TrendingDown'
)
export const TrendingUp = buildIcon(HugeIcons.AnalyticsUpIcon, 'TrendingUp')
export const TriangleAlert = buildIcon(
  HugeIcons.TriangleAlertIcon,
  'TriangleAlert'
)
export const Trophy = buildIcon(HugeIcons.ChampionIcon, 'Trophy')
export const Undo2 = buildIcon(HugeIcons.Undo02Icon, 'Undo2')
export const Ungroup = buildIcon(HugeIcons.UngroupItemsIcon, 'Ungroup')
export const Unlink = buildIcon(HugeIcons.Unlink01Icon, 'Unlink')
export const Upload = buildIcon(HugeIcons.Upload01Icon, 'Upload')
export const User = buildIcon(HugeIcons.UserIcon, 'User')
export const UserCog = buildIcon(HugeIcons.UserSettings01Icon, 'UserCog')
export const UserPlus = buildIcon(HugeIcons.UserAdd01Icon, 'UserPlus')
export const UserRound = buildIcon(HugeIcons.UserCircleIcon, 'UserRound')
export const Users = buildIcon(HugeIcons.UserMultipleIcon, 'Users')
export const UsersRound = buildIcon(HugeIcons.UsersRoundIcon, 'UsersRound')
export const Video = buildIcon(HugeIcons.Video01Icon, 'Video')
export const Wallet = buildIcon(HugeIcons.Wallet01Icon, 'Wallet')
export const WalletCards = buildIcon(HugeIcons.Wallet03Icon, 'WalletCards')
export const Wand2 = buildIcon(HugeIcons.WandIcon, 'Wand2')
export const WandSparkles = buildIcon(HugeIcons.MagicWand01Icon, 'WandSparkles')
export const Webhook = buildIcon(HugeIcons.WebhookIcon, 'Webhook')
export const WifiOff = buildIcon(HugeIcons.WifiOff01Icon, 'WifiOff')
export const Workflow = buildIcon(HugeIcons.WorkflowCircle01Icon, 'Workflow')
export const Wrench = buildIcon(HugeIcons.Wrench01Icon, 'Wrench')
export const WrenchIcon = buildIcon(HugeIcons.Wrench01Icon, 'WrenchIcon')
export const X = buildIcon(HugeIcons.Cancel01Icon, 'X')
export const XCircle = buildIcon(HugeIcons.CancelCircleIcon, 'XCircle')
export const XCircleIcon = buildIcon(HugeIcons.CancelCircleIcon, 'XCircleIcon')
export const XIcon = buildIcon(HugeIcons.Cancel01Icon, 'XIcon')
export const Zap = buildIcon(HugeIcons.FlashIcon, 'Zap')
export const ZoomIn = buildIcon(HugeIcons.ZoomInAreaIcon, 'ZoomIn')
export const ExternalLink = buildIcon(
  HugeIcons.ExternalLinkIcon,
  'ExternalLink'
)

/**
 * 2026-12-12 图标决策新增（用户逐条选定，见 reports/icon-inventory-2026-12-12.html）。
 *
 * 这些图形此前没有 lucide 同名导出，直接用 HugeIcons 名导出，避免再造
 * 「名字对、图形不对」的中间层。命名与已有的 BrainIcon / MicIcon /
 * SignInIcon 一致，业务侧 import 时能一眼看出是 HugeIcons 原生名。
 */
export const Analytics01Icon = buildIcon(
  HugeIcons.Analytics01Icon,
  'Analytics01Icon'
)
export const Audit01Icon = buildIcon(HugeIcons.Audit01Icon, 'Audit01Icon')
export const CalendarCheck01Icon = buildIcon(
  HugeIcons.CalendarCheck01Icon,
  'CalendarCheck01Icon'
)
export const CloudServerIcon = buildIcon(
  HugeIcons.CloudServerIcon,
  'CloudServerIcon'
)
export const DashboardSpeed01Icon = buildIcon(
  HugeIcons.DashboardSpeed01Icon,
  'DashboardSpeed01Icon'
)
export const DiscountTag01Icon = buildIcon(
  HugeIcons.DiscountTag01Icon,
  'DiscountTag01Icon'
)
export const Fire02Icon = buildIcon(HugeIcons.Fire02Icon, 'Fire02Icon')
export const FlowConnectionIcon = buildIcon(
  HugeIcons.FlowConnectionIcon,
  'FlowConnectionIcon'
)
export const Money03Icon = buildIcon(HugeIcons.Money03Icon, 'Money03Icon')
export const Note01Icon = buildIcon(HugeIcons.Note01Icon, 'Note01Icon')
export const ReceiptTextIcon = buildIcon(
  HugeIcons.ReceiptTextIcon,
  'ReceiptTextIcon'
)
export const TaskDone01Icon = buildIcon(
  HugeIcons.TaskDone01Icon,
  'TaskDone01Icon'
)

/**
 * 2026-12-12 定价页性能三项指标决策（见 reports/performance-metric-icons.html）。
 * 成功率沿用 Cardiogram01 图形，但改用原生名，避免业务侧继续依赖 HeartPulse 别名。
 */
export const Cardiogram01Icon = buildIcon(
  HugeIcons.Cardiogram01Icon,
  'Cardiogram01Icon'
)
export const Clock03Icon = buildIcon(HugeIcons.Clock03Icon, 'Clock03Icon')
