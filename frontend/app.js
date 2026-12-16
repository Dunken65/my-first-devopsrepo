async function loadItems() {
 const status=document.getElementById('status');
 const body=document.getElementById('items');
 status.textContent='Загрузка…';
 try {
  const response=await fetch('/api/items');
  if (!response.ok) throw new Error('HTTP '+response.status);
  const items=await response.json();
  body.replaceChildren();
  for (const item of items) {
   const row=document.createElement('tr');
   for (const value of [item.id,item.name]) {
    const cell=document.createElement('td');cell.textContent=value;row.append(cell);
   }
   body.append(row);
  }
  status.textContent='База данных подключена · Получено записей: '+items.length;
  status.className='ok';
 } catch(error) { status.textContent='Ошибка загрузки: '+error.message;status.className='error'; }
}
document.getElementById('refresh').addEventListener('click',loadItems);
loadItems();
