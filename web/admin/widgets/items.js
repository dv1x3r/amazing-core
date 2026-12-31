import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createItemLayout() {
  const grid = new w2grid({
    name: 'itemGrid',
    header: '<i class="fa fa-football"></i> Items',
    url: {
      get: '/api/v1/item/grid',
      remove: '/api/v1/item/remove',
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
      toolbarSearch: true,
      toolbarReload: true,
      searchSave: false,
      lineNumbers: true,
    },
    columns: [
      {
        field: 'icon',
        text: x => x.field ? '' : 'Icon',
        size: '40px',
        render: 'icon-sm',
      },
      {
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
        searchable: 'int',
      },
      {
        field: 'container',
        text: 'Asset Container',
        size: '220px',
        render: 'dropdown',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'name',
        text: 'Item Name',
        size: '200px',
        render: 'text',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'categories',
        text: 'Categories',
        size: '150px',
        render: 'dropdown-multi',
      },
      {
        field: 'slots',
        text: 'Acceptable Slots',
        size: '150px',
        render: 'dropdown-multi',
      },
      {
        field: 'store_theme',
        text: 'Store Theme',
        size: '220px',
        render: 'dropdown',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'interior_container',
        text: 'Interior Container',
        size: '220px',
        render: 'dropdown',
        hidden: true,
      },
      {
        field: 'house',
        text: 'Upgrade Of',
        size: '220px',
        render: 'dropdown',
        hidden: true,
      },
      {
        field: 'house_stage',
        text: 'Stage',
        size: '60px',
        render: 'int',
        hidden: true,
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'container', direction: 'asc' },
    ],
    onAdd: function(event) { openItemPopup(event) },
    onEdit: function(event) { openItemPopup(event) },
    onDblClick: function(event) { openItemPopup(event) },
    onSearch: function(event) { helpers.searchAllFilter(event) },
    onSelect: function(event) { reloadContainer(event) },
    onDelete: async function(event) {
      await event.complete
      loadContainerAssets(0)
    },
  })

  const { containerAssetGrid, loadContainerAssets } = createContainerAssetGrid()

  async function reloadContainer(event) {
    await event.complete
    layout.get('main').tabs.click('container')
    const selection = event.owner.getSelection()
    const record = selection.length == 1 ? event.owner.get(selection[0]) : null
    await loadContainerAssets(record?.container.id ?? 0, record?.container_name)
  }

  const helpLayout = new w2layout({
    name: 'itemHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/items.html')
    },
  })

  const layout = new w2layout({
    name: 'itemLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '50%', resizable: true, html: grid },
      {
        type: 'main',
        tabs: {
          tabs: [
            { id: 'container', text: 'Asset Container', component: containerAssetGrid },
            { id: 'help', text: 'Information', component: helpLayout },
          ],
          onClick: event => tabManager.OnClick(event),
        },
      },
    ],
    onRender: async function(event) {
      loadContainerAssets(0)
      await event.complete
      event.owner.get('main').tabs.click('container')
    },
    onDestroy: function() {
      grid.destroy()
      containerAssetGrid.destroy()
      helpLayout.destroy()
    },
  })

  const tabManager = new helpers.TabManager(layout.get('main').tabs)

  return layout
}

function openItemPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'itemForm',
    url: '/api/v1/item/form',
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
        field: 'oid_type',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/oidtype/dropdown'),
        html: {
          label: 'Container OID',
          attr: 'size="15" placeholder="OID Type"',
          text: ' @oid',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'oid',
        type: 'text',
        html: {
          label: '',
          attr: 'size="20" placeholder="Automatic"',
          anchor: '@oid',
        },
      },
      {
        field: 'container_name',
        type: 'text',
        required: true,
        html: {
          label: 'Container Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'name',
        type: 'text',
        required: true,
        html: {
          label: 'Item Name',
          attr: 'style="width:100%;"',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'categories',
        type: 'enum',
        options: helpers.remoteListOptions('/api/v1/item/category/dropdown'),
        html: {
          label: 'Categories',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'slots',
        type: 'enum',
        options: helpers.remoteListOptions('/api/v1/avatar/slot/dropdown'),
        html: {
          label: 'Acceptable Slots',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'store_theme',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/store/theme/dropdown'),
        html: {
          label: 'Store Theme',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'interior_container',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/container/dropdown'),
        html: {
          label: 'Interior Container',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'house',
        type: 'list',
        options: helpers.remoteListOptions('/api/v1/item/dropdown'),
        html: {
          label: 'Upgrade Of',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'house_stage',
        type: 'int',
        html: {
          label: 'Upgrade Stage',
          attr: 'size="10"',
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
    title: isEditMode ? 'Edit Item' : 'New Item',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 540, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

