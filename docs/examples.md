# Przykłady w uzgodnionej składni

Szkice do oceny składni; nie istnieje jeszcze schemat, więc nic ich nie walidowało. Względem wersji
z rozmowy zamieniono `id` i `bind` na `name`, a wartości podawane przez program zapisano w klamrach.

### 9.1. Kontrahent: okno danych

```xml
<form name="CustomerForm" caption="Kontrahent" onshow="FormShow">
  <tabs>
    <tab caption="Dane podstawowe">
      <fields>
        <edit name="Name" label="Nazwa" required="true" maxlength="200"/>
        <choice name="Kind" label="Rodzaj" as="radio" value="company" onchange="KindChange">
          <item value="company" label="Firma"/>
          <item value="person" label="Osoba fizyczna"/>
        </choice>
        <edit name="NIP" label="NIP" format="nip" visible="{IsCompany}" onchange="NIPChange"/>
        <edit name="PESEL" label="PESEL" format="pesel" visible="{IsPerson}"/>
        <choice name="Country" label="Kraj" source="Countries" value="PL"/>
        <date name="Since" label="Klient od" max="{Today}"/>
        <check name="Active" label="Aktywny" value="true"/>
      </fields>
    </tab>
    <tab caption="Adres">
      <fields>
        <edit name="Street" label="Ulica i numer"/>
        <row label="Kod i miejscowość">
          <edit name="PostalCode" format="postal-code-pl" width="narrow"/>
          <edit name="City" grow="true"/>
        </row>
        <edit name="Email" label="E-mail" format="email"/>
        <edit name="Phone" label="Telefon"/>
      </fields>
    </tab>
    <tab caption="Uwagi">
      <edit name="Notes" lines="8"/>
    </tab>
  </tabs>
  <buttons>
    <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
    <button name="Cancel" caption="Anuluj" cancel="true" onclick="CancelClick"/>
  </buttons>
</form>
```

### 9.2. Faktura: dokument z pozycjami

```xml
<form name="InvoiceForm" caption="Faktura" onshow="FormShow">
  <group caption="Nagłówek">
    <fields columns="2">
      <edit name="Number" label="Numer" readonly="true"/>
      <date name="IssueDate" label="Data wystawienia" required="true" max="{MaxIssueDate}"/>
      <choice name="Customer" label="Nabywca" source="Customers" required="true"/>
      <date name="DueDate" label="Termin płatności"/>
      <choice name="Currency" label="Waluta" source="Currencies" onchange="CurrencyChange"/>
      <number name="Rate" label="Kurs" decimals="4" visible="{IsForeignCurrency}"/>
    </fields>
  </group>

  <table name="Lines" caption="Pozycje" onchange="LineChange" editable="true" editing="always">
    <column field="Name" label="Nazwa" grow="true"><edit required="true"/></column>
    <column field="Quantity" label="Ilość"><number decimals="3" min="0"/></column>
    <column field="Unit" label="J.m."><choice source="Units"/></column>
    <column field="NetPrice" label="Cena netto"><number decimals="2"/></column>
    <column field="VatRate" label="VAT"><choice source="VatRates"/></column>
    <column field="NetValue" label="Wartość netto"><number decimals="2" readonly="true"/></column>
  </table>
  <row>
    <button name="AddLine" caption="Dodaj pozycję" onclick="AddLineClick"/>
    <button name="RemoveLine" caption="Usuń pozycję" enabled="{HasSelectedLine}" onclick="RemoveLineClick"/>
  </row>

  <group caption="Podsumowanie">
    <fields>
      <number name="NetTotal" label="Netto" decimals="2" readonly="true"/>
      <number name="VatTotal" label="VAT" decimals="2" readonly="true"/>
      <number name="GrossTotal" label="Brutto" decimals="2" readonly="true"/>
    </fields>
  </group>

  <group name="SplitPaymentPanel" caption="Podzielona płatność" visible="{RequiresSplitPayment}">
    <note>Ta faktura wymaga adnotacji „mechanizm podzielonej płatności”.</note>
    <check name="SplitPayment" label="Dodaj adnotację"/>
  </group>

  <buttons>
    <button name="Save" caption="Zapisz" default="true" onclick="SaveClick"/>
    <button name="Cancel" caption="Anuluj" cancel="true" onclick="CancelClick"/>
  </buttons>
</form>
```

### 9.3. Lista kontrahentów: okno główne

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
    <edit name="Search" placeholder="Szukaj nazwy lub NIP" grow="true" update="typing" onchange="FilterChange"/>
    <check name="OnlyActive" label="Tylko aktywni" value="true" onchange="FilterChange"/>
  </toolbar>

  <split>
    <table name="Customers" source="Customers" selected="Selected" readonly="true" onactivate="EditExecute">
      <column field="Name" label="Nazwa" grow="true"><edit/></column>
      <column field="NIP" label="NIP"><edit/></column>
      <column field="City" label="Miejscowość"><edit/></column>
      <column field="Since" label="Klient od"><date/></column>
      <column field="Active" label="Aktywny"><check/></column>
    </table>
    <group caption="Szczegóły" visible="{HasSelection}">
      <fields>
        <edit label="Adres" value="{Selected.Address}" readonly="true"/>
        <edit label="E-mail" value="{Selected.Email}" readonly="true"/>
        <edit label="Uwagi" value="{Selected.Notes}" lines="5" readonly="true"/>
      </fields>
    </group>
  </split>

  <status>
    <output value="{CountText}"/>
  </status>
</form>
```
