import { w2form, w2grid, w2layout, w2popup } from '/lib/w2ui.es6.min.js'
import * as helpers from '/lib/w2ui.helpers.js'
import { createContainerAssetGrid } from './containers.js'

export function createSiteFrameLayout() {
  const grid = new w2grid({
    name: 'siteFrameGrid',
    header: '<i class="fa fa-layer-group"></i> Site Frame',
    url: {
      get: '/api/v1/siteframe/grid',
      remove: '/api/v1/siteframe/remove',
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
        field: 'id',
        text: 'ID',
        size: '60px',
        hidden: true,
        sortable: true,
      },
      {
        field: 'container',
        text: 'Asset Container',
        size: '100%',
        render: 'dropdown',
        sortable: true,
      },
      {
        field: 'type_value',
        text: 'Type Value',
        size: '90px',
        render: 'int',
        sortable: true,
      },
    ],
    sortData: [
      { field: 'container', direction: 'asc' },
    ],
    onAdd: function(event) { openSiteFramePopup(event) },
    onEdit: function(event) { openSiteFramePopup(event) },
    onDblClick: function(event) { openSiteFramePopup(event) },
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
    name: 'siteFrameHelpLayout',
    panels: [
      { type: 'main' },
    ],
    onRender: async function(event) {
      await event.complete
      event.owner.load('main', '/admin/pages/site_frame.html')
    },
  })

  const layout = new w2layout({
    name: 'siteFrameLayout',
    padding: 5,
    panels: [
      { type: 'left', size: '270px', resizable: true, html: grid },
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

function openSiteFramePopup(event) {
  const record = event.owner.get(event.detail.recid)
  const isEditMode = record != null
  const form = new w2form({
    name: 'siteFrameForm',
    url: '/api/v1/siteframe/form',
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
        field: 'type_value',
        type: 'int',
        required: true,
        html: {
          label: 'Type Value',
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
    title: isEditMode ? 'Edit Site Frame' : 'New Site Frame',
    body: '<div id="popup-form" style="width: 100%; height: 100%;"></div>',
    width: 600, height: 300, showMax: false, resizable: false,
  })
    .then(() => form.render('#popup-form'))
    .close(() => form.destroy())
}

