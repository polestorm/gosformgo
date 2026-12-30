# Examples in the agreed syntax

Drafts for judging the syntax; no schema exists yet, so nothing has validated them. Compared with the version
from the conversation, `id` and `bind` were replaced by `name`, and values given by the program are written in braces.

### 9.1. Customer: data window

```xml
<form name="CustomerForm" caption="Kontrahent" onshow="FormShow">
  <group as="area" layout="tabbed">
    <group caption="Dane podstawowe">
      <edit name="Name" caption="Nazwa" required="true" maxlength="200"/>
      <choice name="Kind" caption="Rodzaj" as="radio" value="company" onchange="KindChange">
        <item value="company" caption="Firma"/>
        <item value="person" caption="Osoba fizyczna"/>
      </choice>
      <edit name="NIP" caption="NIP" format="nip" visible="{IsCompany}" onchange="NIPChange"/>
      <edit name="PESEL" caption="PESEL" format="pesel" visible="{IsPerson}"/>
      <choice name="Country" caption="Kraj" source="Countries" value="PL"/>
      <date name="Since" caption="Klient od" max="{Today}"/>
      <check name="Active" caption="Aktywny" value="true"/>
    </group>
    <group caption="Adres">
      <edit name="Street" caption="Ulica i numer"/>
      <row caption="Kod i miejscowość">
        <edit name="PostalCode" format="postal-code-pl" width="narrow"/>
        <edit name="City" width="fill"/>
      </row>
      <edit name="Email" caption="E-mail" format="email"/>
      <edit name="Phone" caption="Telefon"/>
    </group>
    <group caption="Uwagi">
      <edit name="Notes" lines="8"/>
    </group>
  </group>
  <buttons>
    <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
    <button name="Cancel" caption="Anuluj" cancel="true" onclick="CancelClick"/>
  </buttons>
</form>
```

### 9.2. Invoice: document with lines

```xml
<form name="InvoiceForm" caption="Faktura" onshow="FormShow">
  <group caption="Nagłówek">
    <group as="area" layout="horizontal">
      <edit name="Number" caption="Numer" readonly="true"/>
      <date name="IssueDate" caption="Data wystawienia" required="true" max="{MaxIssueDate}"/>
      <choice name="Customer" caption="Nabywca" source="Customers" required="true"/>
      <date name="DueDate" caption="Termin płatności"/>
      <choice name="Currency" caption="Waluta" source="Currencies" onchange="CurrencyChange"/>
      <number name="Rate" caption="Kurs" decimals="4" visible="{IsForeignCurrency}"/>
    </group>
  </group>

  <grid name="Lines" caption="Pozycje" onchange="LineChange" editable="true" editing="always">
    <column field="Name" caption="Nazwa" width="fill" required="true"/>
    <column field="Quantity" caption="Ilość" type="number" decimals="3" min="0"/>
    <column field="Unit" caption="J.m." type="choice" source="Units"/>
    <column field="NetPrice" caption="Cena netto" type="number" decimals="2"/>
    <column field="VatRate" caption="VAT" type="choice" source="VatRates"/>
    <column field="NetValue" caption="Wartość netto" type="number" decimals="2" readonly="true"/>
  </grid>
  <row>
    <button name="AddLine" caption="Dodaj pozycję" onclick="AddLineClick"/>
    <button name="RemoveLine" caption="Usuń pozycję" enabled="{HasSelectedLine}" onclick="RemoveLineClick"/>
  </row>

  <group caption="Podsumowanie">
    <number name="NetTotal" caption="Netto" decimals="2" readonly="true"/>
    <number name="VatTotal" caption="VAT" decimals="2" readonly="true"/>
    <number name="GrossTotal" caption="Brutto" decimals="2" readonly="true"/>
  </group>

  <group name="SplitPaymentPanel" caption="Podzielona płatność" visible="{RequiresSplitPayment}">
    <note>Ta faktura wymaga adnotacji „mechanizm podzielonej płatności”.</note>
    <check name="SplitPayment" caption="Dodaj adnotację"/>
  </group>

  <buttons>
    <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
    <button name="Cancel" caption="Anuluj" cancel="true" onclick="CancelClick"/>
  </buttons>
</form>
```

### 9.3. Customer list: main window

```xml
<form name="CustomersWindow" caption="Kontrahenci" onshow="FormShow">
  <actions>
    <action name="New" caption="Nowy" shortcut="Ctrl+N" onexecute="NewExecute"/>
    <action name="Edit" caption="Edytuj" shortcut="Enter" enabled="{HasSelection}" onexecute="EditExecute"/>
    <action name="Delete" caption="Usuń" shortcut="Delete" enabled="{HasSelection}" onexecute="DeleteExecute"/>
    <action name="Export" caption="Eksportuj do CSV" onexecute="ExportExecute"/>
    <action name="Close" caption="Zamknij" onexecute="CloseExecute"/>
  </actions>

  <menu>
    <submenu caption="Plik">
      <menuitem action="Export"/>
      <separator/>
      <menuitem action="Close"/>
    </submenu>
    <submenu caption="Kontrahent">
      <menuitem action="New"/>
      <menuitem action="Edit"/>
      <menuitem action="Delete"/>
    </submenu>
  </menu>

  <toolbar>
    <button action="New"/>
    <button action="Edit"/>
    <button action="Delete"/>
    <separator/>
    <edit name="Search" placeholder="Szukaj nazwy lub NIP" width="fill" update="typing" onchange="FilterChange"/>
    <check name="OnlyActive" caption="Tylko aktywni" value="true" onchange="FilterChange"/>
  </toolbar>

  <split>
    <grid name="Customers" source="Customers" selected="Selected" readonly="true" onactivate="EditExecute">
      <column field="Name" caption="Nazwa" width="fill"/>
      <column field="NIP" caption="NIP"/>
      <column field="City" caption="Miejscowość"/>
      <column field="Since" caption="Klient od" type="date"/>
      <column field="Active" caption="Aktywny" type="check"/>
    </grid>
    <group caption="Szczegóły" visible="{HasSelection}">
      <edit caption="Adres" value="{Selected.Address}" readonly="true"/>
      <edit caption="E-mail" value="{Selected.Email}" readonly="true"/>
      <edit caption="Uwagi" value="{Selected.Notes}" lines="5" readonly="true"/>
    </group>
  </split>

  <status>
    <output value="{CountText}"/>
  </status>
</form>
```
