/**
 * JSON Tree library (a part of jsonTreeViewer)
 * http://github.com/summerstyle/jsonTreeViewer
 *
 * Copyright 2017 Vera Lobacheva (http://iamvera.com)
 * Released under the MIT license (LICENSE.txt)
 */
type JsonContainer = JsonValue[] | { [key: string]: JsonValue }
type JsonValue = JsonContainer | string | number | boolean | null
type Matcher = (node: TreeNode) => boolean
type Handler = (node: TreeNode) => void

function isContainer(value: JsonValue): value is JsonContainer {
  return value !== null && typeof value === 'object'
}

function element<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  className: string
) {
  const el = document.createElement(tag)
  el.className = className
  return el
}

class TreeNode {
  readonly el = element('li', 'jsontree_node')
  readonly childNodes: TreeNode[] = []
  readonly isComplex: boolean
  readonly type: string

  constructor(
    readonly label: string | number | null,
    value: JsonValue,
    isLast: boolean,
    readonly parent: TreeNode | null = null
  ) {
    this.type =
      value === null ? 'null' : Array.isArray(value) ? 'array' : typeof value
    this.isComplex = isContainer(value)
    if (label !== null) {
      const wrapper = element('span', 'jsontree_label-wrapper')
      const key = element('span', 'jsontree_label')
      if (this.isComplex) key.append(element('span', 'jsontree_expand-button'))
      key.append(`"${label}"`)
      key.addEventListener('click', (event) => {
        if (event.altKey) {
          this.toggleMarked()
        } else if (event.shiftKey) {
          document.getSelection()?.removeAllRanges()
          alert(this.getJSONPath())
        } else if (this.isComplex) {
          this.toggle(event.ctrlKey || event.metaKey)
        }
      })
      wrapper.append(key, ' : ')
      this.el.append(wrapper)
    }

    const tag = this.isComplex ? 'div' : 'span'
    const wrapper = element(tag, 'jsontree_value-wrapper')
    const content = element(tag, `jsontree_value jsontree_value_${this.type}`)
    wrapper.append(content)
    if (!isLast) wrapper.append(',')
    this.el.append(wrapper)

    if (!isContainer(value)) {
      content.textContent =
        typeof value === 'string' ? `"${value}"` : String(value)
      return
    }
    this.el.classList.add('jsontree_node_complex')
    if (this.isRoot) this.el.classList.add('jsontree_node_expanded')
    const [open, close] = Array.isArray(value) ? ['[', ']'] : ['{', '}']
    const first = document.createElement('b')
    const last = document.createElement('b')
    first.textContent = open
    last.textContent = close
    const more = element('span', 'jsontree_show-more')
    more.textContent = '…'
    more.addEventListener('click', (event) =>
      this.toggle(event.ctrlKey || event.metaKey)
    )
    const list = element('ul', 'jsontree_child-nodes')
    content.append(first, more, list, last)

    const addChild = (key: string | number, item: JsonValue, last: boolean) => {
      const node = new TreeNode(key, item, last, this)
      this.childNodes.push(node)
      list.append(node.el)
    }
    if (Array.isArray(value)) {
      value.forEach((item, i) => addChild(i, item, i === value.length - 1))
    } else {
      const keys = Object.keys(value).sort()
      keys.forEach((key, i) => addChild(key, value[key], i === keys.length - 1))
    }
    if (this.isEmpty) this.el.classList.add('jsontree_node_empty')
  }

  get isRoot() {
    return !this.parent
  }

  get isEmpty() {
    return this.childNodes.length === 0
  }

  mark() {
    this.el.classList.add('jsontree_node_marked')
  }

  unmark() {
    this.el.classList.remove('jsontree_node_marked')
  }

  toggleMarked() {
    this.el.classList.toggle('jsontree_node_marked')
  }

  expandParent() {
    this.parent?.expand()
    this.parent?.expandParent()
  }

  getJSONPath(dotNotation = false): string {
    if (!this.parent) return '$'
    const suffix =
      this.parent.type === 'array'
        ? `[${this.label}]`
        : dotNotation
        ? `.${this.label}`
        : `['${this.label}']`
    return this.parent.getJSONPath(dotNotation) + suffix
  }

  private setExpanded(expanded: boolean, recursive: boolean) {
    if (this.isEmpty) return
    if (!this.isRoot)
      this.el.classList.toggle('jsontree_node_expanded', expanded)
    if (recursive) {
      this.childNodes.forEach((item) => item.setExpanded(expanded, true))
    }
  }

  expand(recursive = false) {
    this.setExpanded(true, recursive)
  }

  collapse(recursive = false) {
    this.setExpanded(false, recursive)
  }

  toggle(recursive = false) {
    this.setExpanded(
      !this.el.classList.contains('jsontree_node_expanded'),
      recursive
    )
  }

  findChildren(matcher: Matcher, handler: Handler, recursive = false) {
    for (const child of this.childNodes) {
      if (matcher(child)) handler(child)
      if (recursive && child.isComplex)
        child.findChildren(matcher, handler, true)
    }
  }
}

class Tree {
  readonly wrapper = element('ul', 'jsontree_tree clearfix')
  rootNode: TreeNode | null = null

  constructor(public sourceJSONObj: JsonValue, domEl: HTMLElement) {
    this.loadData(sourceJSONObj)
    this.appendTo(domEl)
  }

  loadData(data: JsonValue) {
    if (!isContainer(data)) {
      alert('The root should be an object or an array')
      return
    }
    this.sourceJSONObj = data
    this.rootNode = new TreeNode(null, data, true)
    this.wrapper.replaceChildren(this.rootNode.el)
  }

  appendTo(domEl: HTMLElement) {
    domEl.appendChild(this.wrapper)
  }

  expand(filter?: Matcher) {
    if (filter) {
      for (const child of this.rootNode?.childNodes ?? []) {
        if (child.isComplex && filter(child)) child.expand()
      }
    } else {
      this.rootNode?.expand(true)
    }
  }

  collapse() {
    this.rootNode?.collapse(true)
  }

  toSourceJSON(pretty = false) {
    if (!pretty) return JSON.stringify(this.sourceJSONObj)
    const delimiter = '[%^$#$%^%]'
    return JSON.stringify(this.sourceJSONObj, null, delimiter)
      .split('\n')
      .join('<br />')
      .split(delimiter)
      .join('&nbsp;&nbsp;&nbsp;&nbsp;')
  }

  findAndHandle(matcher: Matcher, handler: Handler) {
    this.rootNode?.findChildren(matcher, handler, true)
  }

  unmarkAll() {
    this.findAndHandle(
      () => true,
      (node) => node.unmark()
    )
  }
}

export const jsonTree = {
  create(data: JsonValue, domEl: HTMLElement) {
    return new Tree(data, domEl)
  },
}
