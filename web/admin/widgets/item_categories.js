import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'

export function createItemCategoryLayout() {
  const grid = new w2grid({
    name: 'itemCategoryGrid',
    header: '<i class="fa fa-tags"></i> Item Categories',
    url: {
      get: '/api/v1/item/category/grid',
      remove: '/api/v1/item/category/remove',
    },
    recid: 'id',
    recordHeight: 28,
    disableCVS: true,
    show: {
      header: true,
      footer: true,
      toolbar: true,
      toolbarAdd: true,
      toolbarEdit: true,
      toolbarDelete: true,
      toolbarSave: false,
      toolbarSearch: false,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'name',
        text: 'Category Name',
        size: '220px',
        render: 'text',
      },
      {
        field: 'is_public',
        text: 'Public',
        size: '70px',
        render: 'toggle',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
      },
    ],
    onAdd: function(event) { openItemCategoryPopup(event) },
    onEdit: function(event) { openItemCategoryPopup(event) },
    onDblClick: function(event) { openItemCategoryPopup(event) },
    onLoad: async function(event) {
      const grid = event.owner
      const data = event.detail.data
      if (data?.status != 'success') return
      const categories = data.records
      categories.forEach(x => {
        x.recid = x.id
        x.w2ui = { children: categories.filter(y => y.parent.id == x.id) }
      })
      data.records = categories.filter(x => x.parent.id == null)
      data.total = data.records.length
      await event.complete
      // expand adds the children to grid.records, so the loop reaches them too
      for (const record of grid.records) {
        grid.expand(record.recid, true)
      }
      grid.refresh()
    },
    onCollapse: function(event) { event.preventDefault() },
  })

  const helpLayout = new w2layout({
    name: 'itemCategoryHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/item_categories.html')
    },
  })

  const layout = new w2layout({
    name: 'itemCategoryLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      {
        type: 'main',
        tabs: {
          tabs: [
            { id: 'help', text: 'Information', component: helpLayout },
          ],
          onClick: event => tabManager.OnClick(event),
        },
      },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.get('main').tabs.click('help')
    },
    onDestroy: function() {
      grid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('main').tabs)

  return layout
}

function openItemCategoryPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'itemCategoryForm',
    url: '/api/v1/item/category/form',
    record: record,
    fields: [
      {
        field: 'id',
        type: 'text',
        html: {
          label: 'ID',
          attr: 'size="15" readonly',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'oid',
        type: 'text',
        html: {
          label: 'Category OID',
          attr: 'size="20" placeholder="Automatic"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'name',
        type: 'text',
        required: true,
        html: {
          label: 'Category Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'parent',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/item/category/dropdown'),
        html: {
          label: 'Parent Category',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'is_public',
        type: 'checkbox',
        html: {
          label: 'Is Public',
          span: 6,
          column: 0,
        },
      },
    ],
    actions: {
      async Save() {
        const res = await this.save()
        if (res.status == 'success') {
          event.owner.reload()
          w2popup.close()
        }
      },
      Cancel() { w2popup.close() },
    },
  })
  w2popup.open({
    title: isEditMode ? 'Edit Item Category' : 'New Item Category',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 340, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

