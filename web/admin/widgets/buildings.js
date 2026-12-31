import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createBuildingLayout() {
  const grid = new w2grid({
    name: 'buildingGrid',
    header: '<i class="fa fa-building"></i> Buildings',
    url: {
      get: '/api/v1/building/grid',
      remove: '/api/v1/building/remove',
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
        field: 'zone',
        text: 'Zone',
        size: '220px',
        render: 'dropdown',
        sortable: true,
        searchAll: true,
        searchable: 'text',
      },
      {
        field: 'default_stage',
        text: 'Default Stage',
        size: '100px',
        render: 'int',
        sortable: true,
      },
    ],
    defaultOperator: {
      'text': 'contains',
    },
    sortData: [
      { field: 'container', direction: 'asc' },
    ],
    onAdd: function(event) { openBuildingPopup(event) },
    onEdit: function(event) { openBuildingPopup(event) },
    onDblClick: function(event) { openBuildingPopup(event) },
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
    name: 'buildingHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/buildings.html')
    },
  })

  const layout = new w2layout({
    name: 'buildingLayout',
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

function openBuildingPopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'buildingForm',
    url: '/api/v1/building/form',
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
        field: 'zone',
        type: 'list',
        required: true,
        options: helpers.remoteListOptions('/api/v1/zone/dropdown'),
        html: {
          label: 'Zone',
          attr: 'style="width:100%;" placeholder="Type to search..."',
          span: 6,
          column: 0,
        },
      },
      {
        field: 'default_stage',
        type: 'int',
        options: { min: 0 },
        html: {
          label: 'Default Stage',
          attr: 'size="10" placeholder="0"',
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
    title: isEditMode ? 'Edit Building' : 'New Building',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 340, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

