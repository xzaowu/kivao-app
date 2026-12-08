// 测试断言按简体中文源文案编写；happy-dom 的 navigator 默认是英文，首次访问会按浏览器语言选成 en-US。
// 这里在任何测试模块加载前把界面语言固定为 zh-CN；需要验证其他语言的测试自行调用 setLocale。
import { useLocaleStore } from "@/stores/use-locale-store";

useLocaleStore.setState({ locale: "zh-CN" });

// 必须在任何测试组件渲染前注册真实 i18next 实例，不能依赖其他测试的导入顺序。
// 动态导入确保先固定语言，再初始化应用的翻译资源；显式等待语言就绪。
const { i18n } = await import("@/i18n");
await i18n.changeLanguage("zh-CN");
