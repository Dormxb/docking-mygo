# docking-mygo 功能补齐建议（对标 Qt Advanced Docking System）

> 依据：qads swarm 调研五册（`~/AIProject/qads-survey/`，qads@5dddedc 对照 docking-mygo beta@d49c223）。
> 状态口径为源码静态对照，未做运行时验收。

## 总览

docking-mygo 已覆盖轻量工作区常用能力：四边停靠、每边标签切换、分割调整、浮动窗口拖回、自动隐藏基础交互、键盘访问。结构性差距集中在三块：**布局树、拖放语义、状态持久化**。

## 第一梯队：结构性差距（决定上限）

### 1. 任意嵌套 DockArea 树
- 现状：`dock_layout.go` 固定为「中央内容 + 四个边区」的嵌套 split，每边仅一个标签组。
- qads 做法：`CDockContainerWidget` 以水平 `CDockSplitter` 为根递归嵌套；插入时方向相同并入现有 splitter，方向不同则创建 splitter 包住旧树和新 area；空节点自动收敛；中心区用 stretch factor 吸收增量空间。
- 建议：把边区从「固定四槽」改为可递归的 area 树节点，splitter 支持任意方向嵌套与空节点清理。这是复杂 IDE/编辑器布局的核心。

### 2. Tab 合并与区域内分割
- 现状：拖放只识别四边落点，落在边区即加入该边标签组；没有拖入区域中心合并标签、按 tab index 插入、区域内分割。
- qads 做法：DockOverlay 五向指示器（上/右/下/左/中心）+ 半透明落点预览 + tab 插入位置提示（`tabInsertIndexAt`）；中心落点合并为标签，外侧落点经 splitter 插入分栏；插入时保存/恢复目标 splitter 尺寸避免挤压。
- 建议：拖拽预览升级为五向落点模型；中心=合并标签（带插入索引），四边=分栏插入。依赖第 1 项的树结构。

### 3. 布局持久化与恢复
- 现状：无保存/恢复 API，状态只在内存。
- qads 做法：带版本的 XML（`Container/Splitter/Area/Widget` 递归编码，记录方向、尺寸、当前标签、浮动标志、浮窗几何、auto-hide 状态）；可选压缩；恢复有预检、防重入、防闪屏、按名称恢复焦点。
- 建议：先做最小可用版——面板归属边区/区域、标签顺序、splitter 比例、浮动窗口几何、auto-hide 状态；格式留版本号。这是用户感知最强的缺失。

## 第二梯队：体验差距（高频痛点）

### 4. 拖拽预览与撤销细节
- qads：动态预览（命中落点时隐藏预览）、内容 pixmap 快照、窗口框预览、Escape/失焦取消、拖动悬停自动打开 auto-hide sidebar（可配延迟）。
- 建议：加内容快照预览与动态落点反馈；拖过 auto-hide rail 时延时展开。

### 5. 细粒度策略配置
- qads：每 widget 的 closable/movable/floatable/pinnable 特性位；全局 flags（双击 undock、中键关闭、按钮显隐、锁定）；area 级允许方向。
- 现状：Panel 只有 ID/Title/Content，操作权限一刀切。
- 建议：Panel 加特性位 + 全局配置结构体。

### 6. 命名布局方案（perspectives）
- qads：多套命名布局的增删列举切换。
- 建议：建立在第 3 项之上，一个名字对应一份序列化状态。

### 7. 标签栏进阶交互
- qads：双击 undock、中键关闭、tab 右键菜单（固定/关闭其他）、标签溢出滚动、图标标签、仅活动标签显示文字、标签菜单按钮。
- 建议：按使用频率挑：中键关闭、双击浮动、右键菜单优先。

## 第三梯队：长期项

- **跨 workspace / 跨容器拖放**：qads 浮动容器本身是 dock 容器，可承载区域互相拖放；docking-mygo 目前只在主窗口与其浮动窗之间移动。
- **主题与组件工厂**：qads 有 DockComponentsFactory（替换 tab/titlebar 组件）、IconProvider、多套内置 stylesheet、焦点高亮。docking-mygo 跟随 MyGo theme，可先做图标注册表。
- **焦点控制器**：独立 focus controller、focused widget/area 查询、焦点高亮。
- **运行时插件装载**：产品扩展能力，qads 本身也不做，单列。

## 建议实施顺序

1. 布局树重构（1）→ 2. 五向拖放与 tab 合并（2）→ 3. 状态持久化（3）
4. 预览细节（4）与特性位（5）可并行
5. perspectives（6）、标签栏进阶（7）随后
跨容器（第三梯队）视产品定位决定。
